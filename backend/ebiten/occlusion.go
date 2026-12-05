package ebiten

import (
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/render"
)

// Occlusion
//
// A frame often begins with what nobody can see: the background of the
// window under a wallpaper, and the home screen with its glass and its dock
// under an app that fills the screen. The renderer drew all of it, and on a
// Raspberry Pi 5 with a 10 inch panel, 1200 by 1920 pixels, every hidden
// layer the size of the screen cost one and a half to two milliseconds of a
// frame of sixteen.
//
// So before a frame is drawn the renderer looks for the last operation at
// the top of the list that covers the whole frame with opaque pixels, and
// draws from there: an opaque fill, a gradient between opaque colours or a
// resident opaque picture, axis aligned, square cornered and unclipped over
// the frame. What lies before it is counted in
// [RendererStats.SkippedOccluded] and is neither drawn, nor planned as the
// backdrop of glass, nor prepared as a layer.
//
// Only the top of the list counts, not the inside of a layer, and only the
// whole frame: a panel over half the screen hides nothing here. That is the
// case that pays, and the one that cannot be wrong.

// SetOcclusion turns the skipping of what an opaque operation over the whole
// frame hides on, which is the default, or off: the switch that lets a
// measurement say what it saves.
func (r *Renderer) SetOcclusion(on bool) { r.noOcclusion = !on }

// occluded returns the index of the last operation at the top of ops that
// covers the whole frame with opaque pixels, or zero.
func (r *Renderer) occluded(l *render.List, ops []render.Op) int {
	if r.noOcclusion || r.frameSize.W <= 0 || r.frameSize.H <= 0 {
		return 0
	}
	frame := geom.Rc(0, 0, r.frameSize.W, r.frameSize.H)
	start := 0
	for i := 0; i < len(ops); i++ {
		if ops[i].Kind == render.OpLayer {
			i += len(layerRange(ops, i))
			continue
		}
		if r.coversFrame(l, ops[i], frame) {
			start = i
		}
	}
	return start
}

// coversFrame reports whether op paints every pixel of frame opaquely.
//
// Up to coverSlack of a device pixel: at a chosen density of 1.75 the
// viewport of a 1920 pixel panel is 1097.142857 logical pixels, and a
// background over it reaches 1919.9999 in float32. What is left uncovered
// is a ten-thousandth of the last column, which the antialiasing of the
// edge never shows.
func (r *Renderer) coversFrame(l *render.List, op render.Op, frame geom.Rect) bool {
	if op.Color.A < 1 || op.CornerRadius > 0 {
		return false
	}
	switch op.Kind {
	case render.OpFillRect:
		if op.Material != 0 {
			m := l.Material(op.Material)
			if m.Kind != render.MaterialGradient || m.Gradient.To.A < 1 {
				return false
			}
		}
	case render.OpImage:
		// Not resident is drawn as nothing, and a picture with
		// transparency lets through what lies behind it.
		if r.textures == nil || !r.textures.opaque(op.Image) {
			return false
		}
	default:
		return false
	}
	xf := r.opXform(l, op.Xform)
	if xf.B != 0 || xf.C != 0 {
		return false
	}
	seen := xf.TransformRect(op.Bounds).Canon().Intersect(r.opClip(l, op.Clip))
	return seen.Min.X <= frame.Min.X+coverSlack && seen.Min.Y <= frame.Min.Y+coverSlack &&
		seen.Max.X >= frame.Max.X-coverSlack && seen.Max.Y >= frame.Max.Y-coverSlack
}

// coverSlack is the part of a device pixel [Renderer.coversFrame] lets an
// opaque operation miss at the edge of the frame.
const coverSlack = 1.0 / 64
