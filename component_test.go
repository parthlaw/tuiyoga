package tuiyoga

import (
	"fmt"
	"testing"
)

func TestComponentMeasurePreferredSize(t *testing.T) {
	c := &Component{
		View:          func() string { return "irrelevant" },
		PreferredSize: Size{Width: 40, Height: 10},
	}

	got := c.Measure(Loose(Size{Width: 80, Height: 24}))

	if want := (Size{Width: 40, Height: 10}); got != want {
		t.Fatalf("Measure = %+v, want %+v", got, want)
	}
}

func TestComponentMeasureClampsToConstraints(t *testing.T) {
	c := &Component{
		View:          func() string { return "x" },
		PreferredSize: Size{Width: 40, Height: 10},
	}

	if got := c.Measure(Tight(Size{Width: 20, Height: 5})); got != (Size{Width: 20, Height: 5}) {
		t.Fatalf("tight: Measure = %+v, want {20 5}", got)
	}
	if got := c.Measure(Loose(Size{Width: 30, Height: 5})); got != (Size{Width: 30, Height: 5}) {
		t.Fatalf("loose: Measure = %+v, want {30 5}", got)
	}
	zero := Constraints{}
	if got := c.Measure(zero); got != (Size{Width: 40, Height: 10}) {
		t.Fatalf("zero constraints: Measure = %+v, want preferred {40 10}", got)
	}
}

func TestComponentMeasureFuncOverridesPreferred(t *testing.T) {
	c := &Component{
		View:          func() string { return "x" },
		PreferredSize: Size{Width: 40, Height: 10},
		MeasureFunc: func(con Constraints) Size {
			// Width-dependent: 100 cells of content wrap at the given width.
			w := min(con.MaxSize.Width, 100)
			h := (100 + w - 1) / w
			return Size{Width: w, Height: h}
		},
	}

	got := c.Measure(Loose(Size{Width: 25, Height: Unbounded}))

	if want := (Size{Width: 25, Height: 4}); got != want {
		t.Fatalf("Measure = %+v, want %+v (H = f(W))", got, want)
	}
}

func TestComponentMeasureFallbackRendersView(t *testing.T) {
	renders := 0
	c := &Component{
		View: func() string {
			renders++
			return "hello\nworld!"
		},
	}

	got := c.Measure(Loose(Size{Width: 80, Height: 24}))

	if want := (Size{Width: 6, Height: 2}); got != want {
		t.Fatalf("Measure = %+v, want %+v", got, want)
	}
	if renders != 1 {
		t.Fatalf("View rendered %d times during one Measure, want 1", renders)
	}
}

func TestComponentMeasureDoesNotCallSetSize(t *testing.T) {
	c := &Component{
		View:          func() string { return "x" },
		PreferredSize: Size{Width: 4, Height: 1},
		SetSize:       func(w, h int) { t.Errorf("SetSize called during Measure with %dx%d", w, h) },
	}
	c.Measure(Loose(Size{Width: 80, Height: 24}))
}

func TestComponentLayoutStoresRectAndSetsSize(t *testing.T) {
	var gotW, gotH, calls int
	c := &Component{
		View: func() string { return "x" },
		SetSize: func(w, h int) {
			gotW, gotH, calls = w, h, calls+1
		},
	}

	r := c.Layout(7, 9, Tight(Size{Width: 30, Height: 12}))

	if r != (Rect{X: 7, Y: 9, Size: Size{Width: 30, Height: 12}}) {
		t.Fatalf("Layout rect = %+v, want {7 9 {30 12}}", r)
	}
	if calls != 1 || gotW != 30 || gotH != 12 {
		t.Fatalf("SetSize called %d times with %dx%d, want once with 30x12", calls, gotW, gotH)
	}
}

func TestComponentLayoutWithoutSetSize(t *testing.T) {
	c := &Component{View: func() string { return "static" }}
	r := c.Layout(0, 0, Tight(Size{Width: 10, Height: 3}))
	if r.Size != (Size{Width: 10, Height: 3}) {
		t.Fatalf("Layout rect size = %+v, want {10 3}", r.Size)
	}
}

func TestComponentSetSizeRunsBeforeRender(t *testing.T) {
	var order []string
	c := &Component{
		View: func() string {
			order = append(order, "render")
			return "x"
		},
		SetSize: func(w, h int) { order = append(order, "setsize") },
	}

	c.Layout(0, 0, Tight(Size{Width: 5, Height: 1}))
	_ = c.Render()

	if len(order) != 2 || order[0] != "setsize" || order[1] != "render" {
		t.Fatalf("call order = %v, want [setsize render]", order)
	}
}

func TestComponentRenderIsFreshEveryCall(t *testing.T) {
	n := 0
	c := &Component{
		View: func() string {
			n++
			return fmt.Sprintf("render %d", n)
		},
	}

	if got := c.Render(); got != "render 1" {
		t.Fatalf("first View = %q, want %q", got, "render 1")
	}
	if got := c.Render(); got != "render 2" {
		t.Fatalf("second View = %q, want %q (must be fresh)", got, "render 2")
	}
}

func TestComponentRenderSupportsANSIAndMultiline(t *testing.T) {
	styled := "\x1b[1mline1\x1b[0m\nline2"
	c := &Component{View: func() string { return styled }}
	if got := c.Render(); got != styled {
		t.Fatalf("View = %q, want the styled string unchanged", got)
	}
}

func TestComponentRepeatedLayoutCycles(t *testing.T) {
	var sizes []Size
	c := &Component{
		View:    func() string { return "x" },
		SetSize: func(w, h int) { sizes = append(sizes, Size{Width: w, Height: h}) },
	}

	c.Layout(0, 0, Tight(Size{Width: 80, Height: 24}))
	c.Layout(0, 0, Tight(Size{Width: 40, Height: 12}))

	want := []Size{{Width: 80, Height: 24}, {Width: 40, Height: 12}}
	if len(sizes) != 2 || sizes[0] != want[0] || sizes[1] != want[1] {
		t.Fatalf("SetSize history = %v, want %v (resize must redeliver allocation)", sizes, want)
	}
}
