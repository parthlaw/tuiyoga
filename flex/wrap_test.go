package flex

import (
	"testing"

	"github.com/parthlaw/tuiyoga"
)

// wrapText simulates wrapping text: at width w its height is ceil(cols/w).
type wrapText struct {
	cols     int
	measures int
	gotC     tuiyoga.Constraints
	rect     tuiyoga.Rect
}

func (n *wrapText) Measure(c tuiyoga.Constraints) tuiyoga.Size {
	n.measures++
	w := n.cols
	if c.MaxSize.Width > 0 && c.MaxSize.Width < w {
		w = c.MaxSize.Width
	}
	if w < 1 {
		w = 1
	}
	return tuiyoga.Size{Width: w, Height: (n.cols + w - 1) / w}
}

func (n *wrapText) Layout(x, y int, c tuiyoga.Constraints) tuiyoga.Rect {
	n.gotC = c
	n.rect = tuiyoga.Rect{X: x, Y: y, Size: c.MaxSize}
	return n.rect
}

func (n *wrapText) Render() string { return "" }

func TestRowShrinkRemeasuresHeights(t *testing.T) {
	a := &wrapText{cols: 60}
	b := &wrapText{cols: 60}
	f := NewFlex(Horizontal, 0, NewElement(a).Shrink(1), NewElement(b).Shrink(1))

	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	// Widths shrink 40 -> 20 each; each text re-wraps to 3 lines and the
	// row height reflects that (the old engine reported height 2).
	if want := (tuiyoga.Size{Width: 40, Height: 3}); r.Size != want {
		t.Fatalf("size = %+v, want %+v", r.Size, want)
	}
	if a.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 3}) {
		t.Fatalf("a constraints = %+v, want tight 20x3", a.gotC)
	}
	if b.rect.X != 20 {
		t.Fatalf("b at x=%d, want 20", b.rect.X)
	}
}

func TestRowMeasureReportsRemeasuredHeight(t *testing.T) {
	f := NewFlex(Horizontal, 0,
		NewElement(&wrapText{cols: 60}).Shrink(1),
		NewElement(&wrapText{cols: 60}).Shrink(1),
	)

	if got, want := f.Measure(tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10})), (tuiyoga.Size{Width: 40, Height: 3}); got != want {
		t.Fatalf("measure = %+v, want %+v", got, want)
	}
}

func TestColumnRemeasuresHeights(t *testing.T) {
	a := &wrapText{cols: 60}
	b := &wrapText{cols: 60}
	f := NewFlex(Vertical, 0, NewElement(a), NewElement(b))

	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 20, Height: 50}))

	if want := (tuiyoga.Size{Width: 20, Height: 6}); r.Size != want {
		t.Fatalf("size = %+v, want %+v", r.Size, want)
	}
	if a.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 3}) || b.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 3}) {
		t.Fatalf("constraints = %+v / %+v, want tight 20x3", a.gotC, b.gotC)
	}
	if b.rect.Y != 3 {
		t.Fatalf("b at y=%d, want 3", b.rect.Y)
	}
}

func TestColumnStretchAllocatesContainerWidth(t *testing.T) {
	a := &wrapText{cols: 20}
	b := &wrapText{cols: 20}
	f := NewFlex(Vertical, 0, NewElement(a), NewElement(b).WithAlignSelf(AlignStretch))

	f.Layout(0, 0, tuiyoga.Constraints{MinSize: tuiyoga.Size{Width: 30, Height: 0}, MaxSize: tuiyoga.Size{Width: 30, Height: 50}})

	if a.gotC.MaxSize.Width != 20 {
		t.Fatalf("a width = %d, want 20 (own width)", a.gotC.MaxSize.Width)
	}
	if b.gotC.MaxSize.Width != 30 {
		t.Fatalf("b width = %d, want 30 (stretched)", b.gotC.MaxSize.Width)
	}
}

func TestNestedRowColumnRemeasures(t *testing.T) {
	text := &wrapText{cols: 60}
	col := NewElement(NewFlex(Vertical, 0, NewElement(text))).Shrink(1)
	leaf := NewElement(&fakeNode{measured: tuiyoga.Size{Width: 10, Height: 1}}).Fixed(10, 1)

	row := NewFlex(Horizontal, 0, col, leaf)
	r := row.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 30, Height: 10}))

	// The column shrinks 30 -> 20 wide, its text re-wraps to 3 lines, and
	// the row's height reflects the re-measured column.
	if want := (tuiyoga.Size{Width: 30, Height: 3}); r.Size != want {
		t.Fatalf("row size = %+v, want %+v", r.Size, want)
	}
	if text.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 3}) {
		t.Fatalf("text constraints = %+v, want tight 20x3", text.gotC)
	}
	if got := row.last.rects[1].X; got != 20 {
		t.Fatalf("leaf at x=%d, want 20", got)
	}
}

func TestFullyFixedChildNeverMeasured(t *testing.T) {
	n := &fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(n).Fixed(9, 2))

	f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if n.measures != 0 {
		t.Fatalf("measures = %d, want 0", n.measures)
	}
}

func TestHeightFixedChildMeasuredOnce(t *testing.T) {
	n := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(n).Fixed(0, 1))

	f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if n.measures != 1 {
		t.Fatalf("measures = %d, want 1", n.measures)
	}
}

func TestFlexibleChildMeasuredTwice(t *testing.T) {
	// Once for the natural width, once to re-measure height under the
	// final allocated width.
	n := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(n))

	f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if n.measures != 2 {
		t.Fatalf("measures = %d, want 2", n.measures)
	}
}

func TestColumnBasisSetsHeight(t *testing.T) {
	n := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	f := NewFlex(Vertical, 0, NewElement(n).Basis(7))

	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if n.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 5, Height: 7}) {
		t.Fatalf("constraints = %+v, want tight 5x7", n.gotC)
	}
	if r.Size != (tuiyoga.Size{Width: 5, Height: 7}) {
		t.Fatalf("size = %+v, want 5x7", r.Size)
	}
}
