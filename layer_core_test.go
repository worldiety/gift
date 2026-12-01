package gift_test

import (
	"testing"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/render"
)

var layerType = gift.RegisterType("test.Layer")

// layerLeaf is transLeaf with Element.Layer set.
type layerLeaf struct {
	hidden bool
	spec   gift.TransitionSpec
}

func (v layerLeaf) ViewType() gift.TypeID { return layerType }

func (v layerLeaf) Build(*gift.BuildContext) gift.Element {
	return gift.Element{
		Key:        "layer",
		Layouter:   fixedLayouter{geom.Sz(100, 50)},
		Painter:    transPainter{transColour},
		Hidden:     v.hidden,
		Transition: v.spec,
		Layer:      true,
	}
}

// layerOf returns the layer op of list and the resolved transform of its
// content.
func layerOf(t *testing.T, list *render.List) (render.Op, geom.Affine2D) {
	t.Helper()
	ops := list.Ops()
	for i, op := range ops {
		if op.Kind != render.OpLayer {
			continue
		}
		if op.LayerOps() != 1 || i+1 >= len(ops) || ops[i+1].Color != transColour {
			t.Fatalf("the layer does not hold exactly the node's fill: %+v", op)
		}
		return op, list.Xform(ops[i+1].Xform)
	}
	t.Fatal("no layer in the list")
	return render.Op{}, geom.Affine2D{}
}

// TestALayerMovedByATransitionKeepsItsContent is what Element.Layer is for:
// during a slide only the composite moves, so a backend can reuse the picture.
func TestALayerMovedByATransitionKeepsItsContent(t *testing.T) {
	hidden := false
	now := time.Duration(0)
	app := gift.New(gift.Options{Root: func(*gift.Context) gift.View {
		return layerLeaf{hidden: hidden, spec: gift.TransitionSpec{Parked: geom.Pt(1, 0), Duration: testTransition}}
	}})
	frame := func() *render.List {
		app.BeginInput(now)
		if err := app.Update(geom.Sz(200, 200)); err != nil {
			t.Fatal(err)
		}
		return app.Paint()
	}

	restList := frame()
	restOp, restContent := layerOf(t, restList)
	restAt := restList.Xform(restOp.Xform).TransformRect(restOp.Bounds)
	if got := restOp.Bounds; got != geom.Rc(0, 0, 100, 50) {
		t.Errorf("the layer covers %v, want the node's bounds", got)
	}
	if got := restContent.TransformRect(restOp.Bounds); got != geom.Rc(0, 0, 100, 50) {
		t.Errorf("the content lands at %v in the texture", got)
	}

	hidden = true
	app.Invalidate()
	frame()
	now += testTransition / 2
	midList := frame()
	midOp, midContent := layerOf(t, midList)
	if midContent != restContent {
		t.Errorf("the content moved with the transition: %v, was %v", midContent, restContent)
	}
	midAt := midList.Xform(midOp.Xform).TransformRect(midOp.Bounds)
	if !(midAt.Min.X > restAt.Min.X) {
		t.Errorf("the composite did not move: at %v, was %v", midAt, restAt)
	}
}

// TestATransitionIsALayerOnlyWhileItMoves: a node without Element.Layer is
// painted as one for exactly the frames its transition moves it.
func TestATransitionIsALayerOnlyWhileItMoves(t *testing.T) {
	hasLayer := func(l *render.List) bool {
		for _, op := range l.Ops() {
			if op.Kind == render.OpLayer {
				return true
			}
		}
		return false
	}
	ta := newTransApp(t, gift.TransitionSpec{Parked: geom.Pt(1, 0), Duration: testTransition}, false)
	if hasLayer(ta.frame()) {
		t.Error("a node at rest was painted as a layer")
	}
	if !hasLayer(ta.set(true)) {
		t.Error("the first frame of the movement, in which the node has not moved yet, was not a layer")
	}
	if !hasLayer(ta.advance(testTransition / 2)) {
		t.Error("a node its transition is moving was not painted as a layer")
	}
	ta.set(false)
	ta.advance(2 * testTransition)
	if hasLayer(ta.frame()) {
		t.Error("the node stayed a layer after it came to rest")
	}
}

var zoomType = gift.RegisterType("test.Zoom")

// zoomLeaf paints its fill zoomed by s about its origin, in a layer of its
// painter with corners of radius r.
type zoomLeaf struct {
	s, r float32
}

func (v zoomLeaf) ViewType() gift.TypeID { return zoomType }

func (v zoomLeaf) Build(*gift.BuildContext) gift.Element {
	return gift.Element{
		Key:      "zoom",
		Layouter: fixedLayouter{geom.Sz(100, 50)},
		Painter: paintFunc(func(ctx *gift.PaintContext) {
			b := ctx.Bounds()
			ctx.PushTransform(geom.Scale(v.s, v.s))
			ctx.PushLayer(b, v.r)
			ctx.Add(render.Op{Kind: render.OpFillRect, Bounds: b, Color: transColour})
			ctx.PopLayer()
			ctx.PopTransform()
		}),
	}
}

type paintFunc func(*gift.PaintContext)

var paintLeafType = gift.RegisterType("test.PaintLeaf")

// paintLeaf is a 10x10 leaf painted by p.
type paintLeaf struct{ p paintFunc }

func (v paintLeaf) ViewType() gift.TypeID { return paintLeafType }

func (v paintLeaf) Build(*gift.BuildContext) gift.Element {
	return gift.Element{Key: "leaf", Layouter: fixedLayouter{geom.Sz(10, 10)}, Painter: v.p}
}

func (f paintFunc) Paint(ctx *gift.PaintContext) { f(ctx) }

// TestAPainterLayerIsRoundedAndKeepsItsContentWhileItZooms is what
// PaintContext.PushLayer is for: a rounded clip that follows a zoom, whose
// picture a backend can reuse in every frame of it.
func TestAPainterLayerIsRoundedAndKeepsItsContentWhileItZooms(t *testing.T) {
	zoom := float32(0.25)
	app := gift.New(gift.Options{Root: func(*gift.Context) gift.View { return zoomLeaf{s: zoom, r: 10} }})
	app.SetDensity(2)
	frame := func() *render.List {
		app.Invalidate()
		if err := app.Update(geom.Sz(200, 200)); err != nil {
			t.Fatal(err)
		}
		return app.Paint()
	}

	small := frame()
	smallOp, smallContent := layerOf(t, small)
	if smallOp.CornerRadius != 10 {
		t.Errorf("the layer has corners of %v, want 10", smallOp.CornerRadius)
	}
	if got := smallOp.LayerScale(); got != 2 {
		t.Errorf("the layer is rasterised at %v, want the density of 2 without the zoom", got)
	}
	if got := small.Xform(smallOp.Xform).TransformRect(smallOp.Bounds); got != geom.Rc(0, 0, 50, 25) {
		t.Errorf("the zoomed layer lands at %v", got)
	}

	zoom = 1
	full := frame()
	fullOp, fullContent := layerOf(t, full)
	if fullContent != smallContent {
		t.Errorf("the content changed with the zoom: %v, was %v", fullContent, smallContent)
	}
	if got := full.Xform(fullOp.Xform).TransformRect(fullOp.Bounds); got != geom.Rc(0, 0, 200, 100) {
		t.Errorf("the layer lands at %v", got)
	}
}

func TestAPainterPopsItsLayerInOrder(t *testing.T) {
	for name, paint := range map[string]func(*gift.PaintContext){
		"left open": func(ctx *gift.PaintContext) { ctx.PushLayer(ctx.Bounds(), 4) },
		"popped twice": func(ctx *gift.PaintContext) {
			ctx.PushLayer(ctx.Bounds(), 4)
			ctx.PopLayer()
			ctx.PopLayer()
		},
		"nested": func(ctx *gift.PaintContext) {
			ctx.PushLayer(ctx.Bounds(), 4)
			ctx.PushLayer(ctx.Bounds(), 4)
		},
		"the transform under it popped first": func(ctx *gift.PaintContext) {
			ctx.PushTransform(geom.Scale(2, 2))
			ctx.PushLayer(ctx.Bounds(), 4)
			ctx.PopTransform()
		},
		"a transform inside it left pushed": func(ctx *gift.PaintContext) {
			ctx.PushLayer(ctx.Bounds(), 4)
			ctx.PushTransform(geom.Scale(2, 2))
			ctx.PopLayer()
		},
	} {
		t.Run(name, func(t *testing.T) {
			app := gift.New(gift.Options{Root: func(*gift.Context) gift.View {
				return paintLeaf{paint}
			}})
			if err := app.Update(geom.Sz(20, 20)); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			app.Paint()
		})
	}
}
