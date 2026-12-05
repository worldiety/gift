package ebiten

import (
	"testing"

	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/render"
)

// stillFrame is a home screen with something moving over it: a wallpaper,
// two panels over most of it and a small piece at x.
func stillFrame(l *render.List, wall render.Color, x float32) {
	l.Reset()
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: wall})
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 95), Color: render.RGB(200, 200, 200)})
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 5, 100, 100), Color: render.RGB(180, 180, 180)})
	l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(x, 40, x+10, 50), Color: render.RGB(255, 0, 0)})
}

func submitStill(t *testing.T, r *Renderer, l *render.List, frames *uint64) RendererStats {
	t.Helper()
	r.BeginFrame(geom.Sz(100, 100))
	r.Submit(l)
	r.EndFrame()
	*frames += uint64(l.Len())
	s := r.Stats()
	if s.Accounted() != *frames {
		t.Fatalf("Accounted() = %d, want the %d submitted ops: %+v", s.Accounted(), *frames, s)
	}
	return s
}

// The part that stands still under a moving piece is drawn into a texture
// once it stood still in two frames in a row, and then reused.
func TestTheStillPartOfAFrameIsDrawnOnceAndThenReused(t *testing.T) {
	r, _ := newHeadlessRenderer(t)
	var l render.List
	var n uint64
	wall := render.RGB(20, 30, 60)
	for i, want := range []struct{ hits, draws uint64 }{
		{0, 0}, // nothing to compare with
		{0, 0}, // still for the first time
		{0, 1}, // still twice: drawn into the texture
		{1, 1}, // reused
		{2, 1},
	} {
		stillFrame(&l, wall, float32(10*i))
		s := submitStill(t, r, &l, &n)
		if s.Layers.StillHits != want.hits || s.Layers.StillDraws != want.draws {
			t.Fatalf("frame %d: hits %d draws %d, want %d %d", i, s.Layers.StillHits, s.Layers.StillDraws, want.hits, want.draws)
		}
	}
	if s := r.Stats(); s.Layers.Reused < 6 {
		t.Fatalf("the reused frames did not account for their still part: %+v", s.Layers)
	}

	// A change in the still part draws the frame as it is again.
	stillFrame(&l, render.RGB(60, 30, 20), 70)
	if s := submitStill(t, r, &l, &n); s.Layers.StillHits != 2 || s.Layers.StillDraws != 1 {
		t.Fatalf("after a change of the wallpaper: %+v", s.Layers)
	}
}

// What does not begin opaque over the frame, or costs less than the
// texture, is drawn as it is.
func TestAStillPartIsKeptOnlyWhenItPays(t *testing.T) {
	for name, frame := range map[string]func(l *render.List, x float32){
		"not opaque": func(l *render.List, x float32) {
			l.Reset()
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: render.RGBA(20, 30, 60, 128)})
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: render.RGB(200, 200, 200)})
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(x, 40, x+10, 50), Color: render.RGB(255, 0, 0)})
		},
		"cheap": func(l *render.List, x float32) {
			l.Reset()
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(0, 0, 100, 100), Color: render.RGB(20, 30, 60)})
			l.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(x, 40, x+10, 50), Color: render.RGB(255, 0, 0)})
		},
	} {
		r, _ := newHeadlessRenderer(t)
		var l render.List
		var n uint64
		for i := range 5 {
			frame(&l, float32(10*i))
			if s := submitStill(t, r, &l, &n); s.Layers.StillDraws != 0 {
				t.Fatalf("%s: kept in frame %d", name, i)
			}
		}
	}
}

// Off, for a measurement.
func TestTheStillPartCanBeTurnedOff(t *testing.T) {
	r, _ := newHeadlessRenderer(t)
	r.SetStillPart(false)
	var l render.List
	var n uint64
	for i := range 5 {
		stillFrame(&l, render.RGB(20, 30, 60), float32(10*i))
		if s := submitStill(t, r, &l, &n); s.Layers.StillDraws != 0 {
			t.Fatalf("off, kept in frame %d", i)
		}
	}
}

// Control Center held still under a finger: the whole frame stands still,
// and its glass reads the screen live. The texture of what lies under it is
// kept, and the frame does not fall back to drawing it all as it is.
func TestTheStillPartEndsBeforeLiveGlass(t *testing.T) {
	r, _ := newHeadlessRenderer(t)
	var l render.List
	var n uint64
	frame := func(y float32) {
		stillFrame(&l, render.RGB(20, 30, 60), 0)
		addGlass(&l, geom.Rc(0, y-60, 100, y), 12, render.NewGlass().Quality(render.Reduced))
	}
	for i, y := range []float32{10, 20, 30, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40} {
		frame(y)
		s := submitStill(t, r, &l, &n)
		if i < 2 {
			continue
		}
		if s.Layers.StillDraws != 1 || s.Layers.StillHits != uint64(i-2) {
			t.Fatalf("frame %d: hits %d draws %d, want %d 1", i, s.Layers.StillHits, s.Layers.StillDraws, i-2)
		}
	}
}

// A still part longer than the texture is drawn only once it held for a
// while, over the texture there is; until then that texture shows the start
// of the frame.
func TestALongerStillPartReplacesTheTextureOnceItHeld(t *testing.T) {
	r, _ := newHeadlessRenderer(t)
	var l render.List
	var n uint64
	wall := render.RGB(20, 30, 60)
	for i := range 3 {
		stillFrame(&l, wall, float32(10*i))
		submitStill(t, r, &l, &n)
	}
	// The piece stops at 20: from here on the whole frame stands still, the
	// first frame with it as the frame before.
	for i := range stillUpgrade + 2 {
		stillFrame(&l, wall, 20)
		s := submitStill(t, r, &l, &n)
		want := uint64(1)
		if i >= stillUpgrade {
			want = 2
		}
		if s.Layers.StillDraws != want {
			t.Fatalf("still frame %d: %d draws, want %d", i, s.Layers.StillDraws, want)
		}
	}
	// And moves again: the texture of the whole frame no longer shows its
	// start, the one it was drawn over still does, and is used at once.
	hits := r.Stats().Layers.StillHits
	stillFrame(&l, wall, 50)
	if s := submitStill(t, r, &l, &n); s.Layers.StillDraws != 2 || s.Layers.StillHits != hits+1 {
		t.Fatalf("after the piece moved again: %+v", s.Layers)
	}
}

// The still part is a cache of drawing and nothing else: glass after it
// reads what it reads without it, live where it is live, and does not
// take the texture for a picture behind it.
func TestGlassAfterTheStillPartReadsWhatItReadsWithoutIt(t *testing.T) {
	type glass struct{ ops, static, fallbacks uint64 }
	run := func(on bool) []glass {
		r, _ := newHeadlessRenderer(t)
		r.SetStillPart(on)
		var l render.List
		var n uint64
		var out []glass
		for i := range 6 {
			stillFrame(&l, render.RGB(20, 30, 60), float32(10*i))
			// Away from the moving piece, over the panels of the still part.
			addGlass(&l, geom.Rc(65, 10, 95, 35), 8, render.NewGlass().Quality(render.Reduced))
			s := submitStill(t, r, &l, &n)
			out = append(out, glass{s.GlassOps, s.GlassStaticOps, s.GlassFallbacks})
		}
		if on && r.Stats().Layers.StillHits == 0 {
			t.Fatal("the still part was not used")
		}
		return out
	}
	with, without := run(true), run(false)
	for i := range with {
		if with[i] != without[i] {
			t.Fatalf("frame %d: glass with the still part %+v, without %+v", i, with[i], without[i])
		}
	}
}
