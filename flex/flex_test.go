package flex

import (
	"testing"

	"github.com/parthlaw/tuiyoga"
)

type fakeNode struct {
	measured tuiyoga.Size
	view     string
	rect     tuiyoga.Rect
	gotC     tuiyoga.Constraints
	measures int
}

func (n *fakeNode) Measure(c tuiyoga.Constraints) tuiyoga.Size {
	n.measures++
	return c.Clamp(n.measured)
}

func (n *fakeNode) Layout(x, y int, c tuiyoga.Constraints) tuiyoga.Rect {
	n.gotC = c
	s := c.Clamp(n.measured)
	if c.MinSize == c.MaxSize {
		s = c.MaxSize
	}
	n.rect = tuiyoga.Rect{X: x, Y: y, Size: s}
	return n.rect
}

func (n *fakeNode) Render() string { return n.view }

func TestLayoutHorizontalWithGap(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 2}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}
	f := NewFlex(Horizontal, 2, NewElement(a), NewElement(b))

	r := f.Layout(10, 20, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if want := (tuiyoga.Size{Width: 10, Height: 2}); r.Size != want {
		t.Fatalf("size = %+v, want %+v", r.Size, want)
	}
	if a.rect.X != 10 || a.rect.Y != 20 {
		t.Fatalf("a at (%d,%d), want (10,20)", a.rect.X, a.rect.Y)
	}
	if b.rect.X != 17 || b.rect.Y != 20 {
		t.Fatalf("b at (%d,%d), want (17,20)", b.rect.X, b.rect.Y)
	}
	if a.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 5, Height: 2}) {
		t.Fatalf("a constraints = %+v, want tight 5x2", a.gotC)
	}
	if b.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 3, Height: 1}) {
		t.Fatalf("b constraints = %+v, want tight 3x1", b.gotC)
	}
}

func TestLayoutVerticalWithGap(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 2}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}
	f := NewFlex(Vertical, 1, NewElement(a), NewElement(b))

	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if want := (tuiyoga.Size{Width: 5, Height: 4}); r.Size != want {
		t.Fatalf("size = %+v, want %+v", r.Size, want)
	}
	if a.rect.X != 0 || a.rect.Y != 0 {
		t.Fatalf("a at (%d,%d), want (0,0)", a.rect.X, a.rect.Y)
	}
	if b.rect.X != 0 || b.rect.Y != 3 {
		t.Fatalf("b at (%d,%d), want (0,3)", b.rect.X, b.rect.Y)
	}
}

func TestBasisOverridesMeasure(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(a).Basis(7))

	f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if a.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 7, Height: 1}) {
		t.Fatalf("a constraints = %+v, want tight 7x1", a.gotC)
	}
}

func TestFixedSizeOverridesMeasure(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(a).Fixed(9, 2))

	f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if a.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 9, Height: 2}) {
		t.Fatalf("a constraints = %+v, want tight 9x2", a.gotC)
	}
}

func TestMeasureIncludesGap(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 2}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}

	row := NewFlex(Horizontal, 3, NewElement(a), NewElement(b))
	if got, want := row.Measure(tuiyoga.Loose(tuiyoga.Size{Width: 100, Height: 100})), (tuiyoga.Size{Width: 13, Height: 2}); got != want {
		t.Fatalf("row measure = %+v, want %+v", got, want)
	}

	col := NewFlex(Vertical, 3, NewElement(a), NewElement(b))
	if got, want := col.Measure(tuiyoga.Loose(tuiyoga.Size{Width: 100, Height: 100})), (tuiyoga.Size{Width: 5, Height: 6}); got != want {
		t.Fatalf("column measure = %+v, want %+v", got, want)
	}
}

func TestNestedFlex(t *testing.T) {
	inner1 := &fakeNode{measured: tuiyoga.Size{Width: 2, Height: 1}}
	inner2 := &fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}
	inner := NewElement(NewFlex(Horizontal, 1, NewElement(inner1), NewElement(inner2)))
	leaf := &fakeNode{measured: tuiyoga.Size{Width: 4, Height: 1}}

	outer := NewFlex(Vertical, 0, inner, NewElement(leaf))
	r := outer.Layout(5, 5, tuiyoga.Loose(tuiyoga.Size{Width: 50, Height: 50}))

	if want := (tuiyoga.Size{Width: 6, Height: 2}); r.Size != want {
		t.Fatalf("size = %+v, want %+v", r.Size, want)
	}
	if inner1.rect.X != 5 || inner1.rect.Y != 5 {
		t.Fatalf("inner1 at (%d,%d), want (5,5)", inner1.rect.X, inner1.rect.Y)
	}
	if inner2.rect.X != 8 || inner2.rect.Y != 5 {
		t.Fatalf("inner2 at (%d,%d), want (8,5)", inner2.rect.X, inner2.rect.Y)
	}
	if leaf.rect.X != 5 || leaf.rect.Y != 6 {
		t.Fatalf("leaf at (%d,%d), want (5,6)", leaf.rect.X, leaf.rect.Y)
	}
}

func TestEmptyFlex(t *testing.T) {
	f := NewFlex(Horizontal, 5)
	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 10, Height: 10}))
	if r.Size != (tuiyoga.Size{}) {
		t.Fatalf("size = %+v, want 0x0", r.Size)
	}
	if got := f.Render(); got != "" {
		t.Fatalf("view = %q, want empty", got)
	}
}

func TestRenderBeforeLayout(t *testing.T) {
	f := NewFlex(Horizontal, 0, NewElement(&fakeNode{view: "x"}))
	if got := f.Render(); got != "" {
		t.Fatalf("view = %q, want empty before Layout", got)
	}
}

func TestFlexView(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 2, Height: 1}, view: "aa"}
	b := &fakeNode{measured: tuiyoga.Size{Width: 2, Height: 1}, view: "bb"}
	f := NewFlex(Horizontal, 1, NewElement(a), NewElement(b))

	f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 20, Height: 5}))

	if got, want := f.Render(), "aa bb"; got != want {
		t.Fatalf("view = %q, want %q", got, want)
	}
}
