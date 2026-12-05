package ebiten

import (
	"image"
	"slices"

	eb "github.com/hajimehoshi/ebiten/v2"

	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/render"
)

// The still part of a frame
//
// While something moves on a screen, most of the screen often stands still
// beneath it: the wallpaper, the glass of a home screen and its cards while
// an app shrinks back into the dock or Control Center comes down. The
// renderer drew all of it every frame, and on a Raspberry Pi 5 with a 10
// inch panel, 1200 by 1920 pixels, the home screen of the kiosk under a
// moving app cost about eight of the fourteen milliseconds of the frame.
//
// So the renderer compares the list with the one of the frame before, from
// the operation an occluder starts it at (see occlusion.go): the operations
// that are equal from the start on, in whole units of the top of the list,
// are the still part. When the still part is the same in two frames in a
// row and covers the frame several times over, it is drawn once into a
// texture of the frame's size, and from then on the frame begins with that
// texture, one quad, and draws only what follows it.
//
// The still part has to begin with an operation that covers the frame
// opaquely, as the texture must, and holds no video, whose pictures change
// under the same operation. It ends before the first glass that reads the
// screen live, which a texture of its own cannot show. It is compared as
// cached layers are; see layers.go.
//
// # Without flicker
//
// The frame drawn with the texture and the frame drawn as it is have to be
// the same picture, or every change between them shows. So the texture is
// only a cache of drawing: the backdrops of the frame's glass are planned
// as they would be without it (see backdrop.go), glass in the still part is
// drawn into the texture over the backdrop it would have on the screen, and
// glass after it reads the same picture as before. The two are the same to
// the pixel, measured on the Raspberry Pi; a first version that made the
// texture the backdrop of the glass after it blurred another picture at the
// rim of a pane, and showed it.
//
// And the textures change seldom, for what drawing one costs. A texture is
// used as long as it shows the start of the frame, also when more of the
// frame stands still than it shows, and a longer still part is kept only
// once it held for stillUpgrade frames. It is then drawn over the texture
// there is, which stays: Control Center held still under a finger is kept
// with the home screen beneath it, and when the finger moves on, the home
// screen alone is at hand again, without a frame drawn as it is and without
// being drawn anew.

// stillMinCost is how many times the area of the frame the still part has to
// cover before it is kept: compositing the texture costs one area of the
// frame, and drawing it into the texture once more.
const stillMinCost = 2

// stillUpgrade is how many frames a still part longer than the texture has
// to hold before a texture of it is drawn. A part that stands still for a
// moment and moves again would otherwise be drawn each time.
const stillUpgrade = 8

// stillPart is what the renderer keeps of the still part of the frame.
type stillPart struct {
	// last are the operations of the frame before, from its occluder on,
	// lastN the length of its still part and held for how many frames in a
	// row that length has not changed.
	last  layerEntry
	lastN int
	held  int
	// tried is set when the still part of held could not be drawn longer
	// than the texture shown.
	tried bool
	// level are the textures, each with the operations it shows from the
	// first of the frame: the still part, and the still part and more, drawn
	// over the first. shown is the one shown this frame.
	level       [2]layerEntry
	shown       int
	hits, draws uint64
}

// SetStillPart turns the keeping of the still part of a frame on, which is
// the default, or off: the switch that lets a measurement say what it saves.
func (r *Renderer) SetStillPart(on bool) { r.noStill = !on }

// still returns how many of ops, from the first, a texture of the still
// part shows this frame, drawing it first if it is to be kept from now on,
// or zero when the frame is drawn as it is. off is the index of ops[0]. The
// backdrops of the frame are planned already, and r.liveAt is the first
// pane that needs a live one.
func (r *Renderer) still(l *render.List, ops []render.Op, off int) int {
	s := &r.stillPart
	if r.noStill || r.frameSize.W <= 0 || r.frameSize.H <= 0 || len(ops) == 0 {
		s.last.valid = false
		return 0
	}
	p := 0
	if s.last.valid {
		p = s.last.commonPrefix(r, l, ops)
	}
	s.last.record(r, l, ops)
	s.last.valid = true
	if p > 0 && p == s.lastN {
		s.held++
	} else {
		s.held, s.tried = 0, false
	}
	s.lastN = p
	frame := geom.Rc(0, 0, r.frameSize.W, r.frameSize.H)
	if !r.coversFrame(l, ops[0], frame) {
		return 0
	}
	n, k := r.stillShown(l, ops)
	need := 1
	if n > 0 {
		need = stillUpgrade
	}
	if p > n && s.held >= need && !s.tried {
		if q := r.stillGrow(l, ops, p, off); q > n {
			return q
		}
		// Not more than is shown; asked again when the still part changes.
		s.tried = true
	}
	if n > 0 {
		s.shown = k
		s.level[k].used = r.drawn
		s.level[0].used = r.drawn
		s.hits++
		r.layerReused += uint64(n)
	}
	return n
}

// stillShown returns how many operations a texture shows when they are the
// first of ops, the longest one, and which one that is; zero when none does.
func (r *Renderer) stillShown(l *render.List, ops []render.Op) (n, k int) {
	for k := len(r.stillPart.level) - 1; k >= 0; k-- {
		if r.stillMatches(k, l, ops) {
			return len(r.stillPart.level[k].ops), k
		}
	}
	return 0, 0
}

// stillMatches reports whether the texture of level k shows the first of
// ops.
func (r *Renderer) stillMatches(k int, l *render.List, ops []render.Op) bool {
	e := &r.stillPart.level[k]
	n := len(e.ops)
	return e.valid && e.w == int(r.frameSize.W) && e.h == int(r.frameSize.H) &&
		n > 0 && n <= len(ops) && e.matches(r, l, ops[:n])
}

// stillGrow draws a texture of the first p of ops, or of fewer when glass
// among them reads the screen live, and returns how many it shows; zero, or
// not more than is shown already, when it draws none. Over the still part a
// texture shows, the second level is drawn; without one, the first, if it
// pays.
func (r *Renderer) stillGrow(l *render.List, ops []render.Op, p, off int) int {
	s := &r.stillPart
	q := p
	if r.liveAt >= off && r.liveAt-off < q {
		q = unitStart(ops, r.liveAt-off)
	}
	w, h := int(r.frameSize.W), int(r.frameSize.H)
	if r.stillMatches(0, l, ops) {
		b := len(s.level[0].ops)
		if n, _ := r.stillShown(l, ops); q <= n {
			return 0
		}
		r.prepareLayers(l, ops[b:q], off+b, r.frameSize)
		r.drawStill(&s.level[1], s.level[0].tex, l, ops[:q], b, off, w, h)
		r.layerReused += uint64(b)
		s.shown = 1
		s.level[0].used = r.drawn
	} else {
		if q == 0 || r.stillCost(l, ops[:q]) < stillMinCost {
			return 0
		}
		r.prepareLayers(l, ops[:q], off, r.frameSize)
		r.drawStill(&s.level[0], nil, l, ops[:q], 0, off, w, h)
		s.level[1].valid = false
		s.shown = 0
	}
	s.draws++
	return q
}

// unitStart returns where the unit of the top of ops that holds ops[k]
// begins: k, or the layer k lies in.
func unitStart(ops []render.Op, k int) int {
	for i := 0; i < len(ops); {
		end := i + 1
		if ops[i].Kind == render.OpLayer {
			end += len(layerRange(ops, i))
		}
		if k < end {
			return i
		}
		i = end
	}
	return len(ops)
}

// drawStill draws ops from the one at from into the texture of e, which is
// the frame's size, over the texture under when there is one, and makes all
// of ops what e shows. It is drawLayer without the layer: the operations are
// in the frame's space, and glass in them is drawn over its static backdrop
// as in the frame.
func (r *Renderer) drawStill(e *layerEntry, under *eb.Image, l *render.List, ops []render.Op, from, off, w, h int) {
	if e.tex == nil || w > e.tw || h > e.th || 2*w*h < e.tw*e.th {
		if e.tex != nil {
			e.tex.Deallocate()
		}
		e.tex = eb.NewImageWithOptions(image.Rect(0, 0, w, h), &eb.NewImageOptions{Unmanaged: true})
		e.tw, e.th = w, h
	} else if r.drawFn == nil {
		e.tex.Clear()
	}
	e.w, e.h = w, h
	r.flush()
	dst := r.dst
	r.dst = e.tex
	if under != nil {
		r.compositeTexture(under, w, h)
	}
	r.drawOps(l, ops[from:], off+from)
	r.flush()
	r.dst = dst
	e.record(r, l, ops)
	e.valid = true
	e.used = r.drawn
}

// compositeStill draws the texture of the still part shown over the whole
// frame.
func (r *Renderer) compositeStill() {
	e := &r.stillPart.level[r.stillPart.shown]
	r.compositeTexture(e.tex, e.w, e.h)
}

// compositeTexture draws the w by h pixels at the top left of tex over the
// whole frame.
func (r *Renderer) compositeTexture(tex *eb.Image, w, h int) {
	frame := geom.Rc(0, 0, r.frameSize.W, r.frameSize.H)
	r.material(MaterialImage, tex)
	r.appendDeviceQuad(frame, geom.Rc(0, 0, float32(w), float32(h)), frame, render.Color{R: 1, G: 1, B: 1, A: 1})
}

// stillCost is how many times the area of the frame the units of ops cover,
// glass twice for its blurred picture.
func (r *Renderer) stillCost(l *render.List, ops []render.Op) float32 {
	area := func(b geom.Rect) float32 {
		if b.IsEmpty() {
			return 0
		}
		return b.Width() * b.Height()
	}
	var sum float32
	for i := 0; i < len(ops); i++ {
		op := ops[i]
		switch op.Kind {
		case render.OpLayer:
			sum += area(r.composite(l, op, r.frameSize).vis)
			i += len(layerRange(ops, i))
		case render.OpMaterial:
			if _, vis, ok := r.materialRegion(l, op); ok {
				sum += 2 * area(vis)
			}
		case render.OpGlyphs:
			// Small marks inside large bounds; their bounds would count
			// the empty space between the letters.
		default:
			sum += area(r.opDevice(l, op))
		}
	}
	return sum / (r.frameSize.W * r.frameSize.H)
}

// evictStill releases a texture of the still part once it went layerMaxIdle
// frames without a use.
func (r *Renderer) evictStill() {
	for k := range r.stillPart.level {
		e := &r.stillPart.level[k]
		if e.tex != nil && r.drawn-e.used > layerMaxIdle {
			e.tex.Deallocate()
			e.tex, e.valid = nil, false
		}
	}
}

// commonPrefix returns how many of ops, from the first, are the operations e
// was recorded from, in whole units of the top of the list: an operation, or
// a layer with all of its operations. It stops before a video, whose
// pictures change under the same operation.
func (e *layerEntry) commonPrefix(r *Renderer, l *render.List, ops []render.Op) int {
	n := min(len(ops), len(e.ops))
	gi, mi, ii := 0, 0, 0
	unit, end := 0, 0
	for k := 0; k < n; k++ {
		if k == end {
			unit, end = k, k+1
			if ops[k].Kind == render.OpLayer {
				end += len(layerRange(ops, k))
			}
		}
		op := &ops[k]
		if op.Kind == render.OpVideo || layerOp(*op) != e.ops[k] || l.Clip(op.Clip) != e.clips[k] || l.Xform(op.Xform) != e.xforms[k] {
			return unit
		}
		if op.Kind == render.OpGlyphs {
			gs := l.Glyphs(op.Glyphs, op.GlyphCount)
			if gi+len(gs) > len(e.glyphs) || !slices.Equal(gs, e.glyphs[gi:gi+len(gs)]) {
				return unit
			}
			gi += len(gs)
		}
		if op.Material != 0 {
			if mi >= len(e.mats) || l.Material(op.Material) != e.mats[mi] {
				return unit
			}
			mi++
		}
		if op.Kind == render.OpImage {
			if ii >= len(e.images) || r.imageStamp(op.Image) != e.images[ii] {
				return unit
			}
			ii++
		}
	}
	if end > n {
		return unit
	}
	return n
}
