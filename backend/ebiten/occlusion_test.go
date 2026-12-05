package ebiten

import (
	"testing"

	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/render"
)

// submitOccluded draws l in a frame of 100 by 100 and returns the stats.
func submitOccluded(t *testing.T, l *render.List) RendererStats {
	t.Helper()
	r, _ := newHeadlessRenderer(t)
	r.BeginFrame(geom.Sz(100, 100))
	r.Submit(l)
	r.EndFrame()
	s := r.Stats()
	if got, want := s.Accounted(), uint64(l.Len()); got != want {
		t.Fatalf("Accounted() = %d, want the %d submitted ops: %+v", got, want, s)
	}
	return s
}

var (
	opRed  = render.RGB(255, 0, 0)
	opBlue = render.RGB(0, 0, 255)
)

// An app over the home screen: what lies under its opaque background over
// the whole window is not drawn.
func TestWhatAnOpaqueFillOverTheFrameHidesIsNotDrawn(t *testing.T) {
	var l render.List
	l.Reset()
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue}) // the window
	l.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: geom.Rc(10, 10, 60, 60), Color: opRed, CornerRadius: 8})
	inner := l.BeginLayer(7, geom.Rc(0, 0, 50, 50), 0, 1)
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 50, 50), Color: opRed, Xform: inner})
	l.EndLayer()
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(-5, -5, 105, 105), Color: opBlue}) // the app
	l.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: geom.Rc(20, 20, 40, 40), Color: opRed, CornerRadius: 4})
	s := submitOccluded(t, &l)
	if s.SkippedOccluded != 4 {
		t.Fatalf("SkippedOccluded = %d, want the window, the card and the layer with its fill: %+v", s.SkippedOccluded, s)
	}
	if s.Ops != 2 {
		t.Fatalf("drew %d ops, want the app and what lies on it", s.Ops)
	}
}

// A gradient between opaque colours hides as a fill does; one that fades
// out does not.
func TestAnOpaqueGradientHidesAndAFadingOneDoesNot(t *testing.T) {
	for _, c := range []struct {
		to   render.Color
		want uint64
	}{{opRed, 1}, {render.RGBA(255, 0, 0, 128), 0}} {
		var l render.List
		l.Reset()
		l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue})
		m := l.AddMaterial(render.LinearGradient(opBlue, c.to).Material())
		l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue, Material: m})
		if s := submitOccluded(t, &l); s.SkippedOccluded != c.want {
			t.Errorf("to %v: SkippedOccluded = %d, want %d", c.to, s.SkippedOccluded, c.want)
		}
	}
}

// Nothing is hidden by what lets anything through or misses a pixel.
func TestWhatDoesNotCoverTheFrameOpaquelyHidesNothing(t *testing.T) {
	half := render.RGBA(0, 0, 255, 128)
	for name, add := range map[string]func(l *render.List){
		"translucent": func(l *render.List) {
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: half})
		},
		"rounded": func(l *render.List) {
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue, CornerRadius: 1})
		},
		"short of the edge": func(l *render.List) {
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 99.5), Color: opBlue})
		},
		"clipped": func(l *render.List) {
			c := l.PushClip(geom.Rc(0, 0, 50, 100))
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue, Clip: c})
			l.PopClip()
		},
		"turned": func(l *render.List) {
			x := l.PushXform(geom.Rotate(0.1))
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(-50, -50, 200, 200), Color: opBlue, Xform: x})
		},
		"a picture that is not resident": func(l *render.List) {
			l.Add(render.Op{Kind: render.OpImage, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue, Image: 3})
		},
		"in a layer": func(l *render.List) {
			inner := l.BeginLayer(9, geom.Rc(0, 0, 100, 100), 0, 1)
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue, Xform: inner})
			l.EndLayer()
		},
	} {
		var l render.List
		l.Reset()
		l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(10, 10, 20, 20), Color: opRed})
		add(&l)
		if s := submitOccluded(t, &l); s.SkippedOccluded != 0 {
			t.Errorf("%s hid %d ops", name, s.SkippedOccluded)
		}
	}
}

// The switch for measurements.
func TestOcclusionCanBeTurnedOff(t *testing.T) {
	var l render.List
	l.Reset()
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(10, 10, 20, 20), Color: opRed})
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: opBlue})
	r, _ := newHeadlessRenderer(t)
	r.SetOcclusion(false)
	r.BeginFrame(geom.Sz(100, 100))
	r.Submit(&l)
	r.EndFrame()
	if s := r.Stats(); s.SkippedOccluded != 0 || s.Ops != 2 {
		t.Fatalf("off, still hid: %+v", s)
	}
}

// At a chosen density the background of a window reaches the edge of the
// frame up to the rounding of float32, and still hides what lies under it:
// a frame of 361 pixels at 2.75 is a viewport of 131.27 logical ones, whose
// float32 times 2.75 is 360.99997.
func TestAWindowAtAFractionalDensityCoversTheFrame(t *testing.T) {
	var l render.List
	l.Reset()
	d := float32(2.75)
	inner := l.PushXform(geom.Scale(d, d))
	v := float32(361.0 / 2.75)
	if v*d >= 361 {
		t.Fatalf("the viewport reaches %v; the test needs one that falls short", v*d)
	}
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 10, 10), Color: opRed, Xform: inner}) // hidden
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, v, v), Color: opBlue, Xform: inner})
	r, _ := newHeadlessRenderer(t)
	r.BeginFrame(geom.Sz(361, 361))
	r.Submit(&l)
	r.EndFrame()
	if s := r.Stats(); s.SkippedOccluded != 1 {
		t.Fatalf("SkippedOccluded = %d, want the fill under the window: %+v", s.SkippedOccluded, s)
	}
}
