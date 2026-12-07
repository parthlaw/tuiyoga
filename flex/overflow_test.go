package flex

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/parthlaw/tuiyoga"
)

// Test A: infeasible main axis. Child A's min (30) exceeds the row's width
// (20): A is allocated its true 30 (min contract honored), but the output
// is clipped to the bound and the sibling emits nothing.
func TestOverflowRowClipsAtBound(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 40, Height: 1}, view: strings.Repeat("a", 40)}
	b := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}, view: "BBBBB"}
	f := NewFlex(Horizontal, 0,
		NewElement(a).Shrink(1).Min(30, 0),
		NewElement(b),
	)

	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 20, Height: 5}))

	if r.Size.Width != 20 {
		t.Fatalf("bound width = %d, want 20", r.Size.Width)
	}
	if a.gotC.MaxSize.Width != 30 {
		t.Fatalf("a alloc width = %d, want 30 (min honored)", a.gotC.MaxSize.Width)
	}
	if got := f.ContentSize(); got != (tuiyoga.Size{Width: 35, Height: 1}) {
		t.Fatalf("content = %+v, want {35 1}", got)
	}

	got := f.Render()
	if w := ansi.StringWidth(got); w != 20 {
		t.Fatalf("output width = %d, want 20", w)
	}
	if strings.Contains(got, "B") {
		t.Fatalf("sibling content leaked into output: %q", got)
	}
}

// Test B: nested overflow (30 in 20 in 15). Each level clips to its own
// bound; the inner overflow never reaches the outer sibling.
func TestOverflowNestedClipsAtEachLevel(t *testing.T) {
	innerChild := &fakeNode{measured: tuiyoga.Size{Width: 40, Height: 1}, view: strings.Repeat("x", 40)}
	innerRow := NewFlex(Horizontal, 0, NewElement(innerChild).Shrink(1).Min(30, 0))
	sibling := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}, view: "SSSSS"}
	outer := NewFlex(Horizontal, 0, NewElement(innerRow), NewElement(sibling))

	r := outer.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 15, Height: 5}))

	if r.Size != (tuiyoga.Size{Width: 15, Height: 1}) {
		t.Fatalf("outer bound = %+v, want {15 1}", r.Size)
	}
	if got := outer.ContentSize(); got != (tuiyoga.Size{Width: 20, Height: 1}) {
		t.Fatalf("outer content = %+v, want {20 1}", got)
	}

	got := outer.Render()
	if w := ansi.StringWidth(got); w != 15 {
		t.Fatalf("output width = %d, want 15", w)
	}
	if strings.Contains(got, "S") {
		t.Fatalf("sibling content leaked into output: %q", got)
	}
}

// Test C: infeasible cross axis. Child min-height 5 in a row forced to
// height 3: output has exactly 3 lines; the excess is reported.
func TestOverflowCrossAxisClipsHeight(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 4, Height: 5}, view: "l1\nl2\nl3\nl4\nl5"}
	f := NewFlex(Horizontal, 0, NewElement(a).Min(0, 5))

	r := f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 3}))

	if r.Size.Height != 3 {
		t.Fatalf("bound height = %d, want 3", r.Size.Height)
	}
	if got := f.ContentSize(); got != (tuiyoga.Size{Width: 4, Height: 5}) {
		t.Fatalf("content = %+v, want {4 5}", got)
	}
	if lines := strings.Split(f.Render(), "\n"); len(lines) != 3 {
		t.Fatalf("output lines = %d, want 3", len(lines))
	}
}

// Test C': column cross axis. Child min-width 30 in a column forced to
// width 20: the child is crushed to 20 (cross-axis infeasibility) but the
// excess is reported.
func TestOverflowColumnReportsCrossWidth(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 30, Height: 1}}
	f := NewFlex(Vertical, 0, NewElement(a).Min(30, 0))

	r := f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 10}))

	if r.Size.Width != 20 {
		t.Fatalf("bound width = %d, want 20", r.Size.Width)
	}
	if got := f.ContentSize().Width; got != 30 {
		t.Fatalf("content width = %d, want 30", got)
	}
	if a.gotC.MaxSize.Width != 20 {
		t.Fatalf("a alloc width = %d, want 20", a.gotC.MaxSize.Width)
	}
}

// Test D: OverflowVisible spans the content extent; the zero value clips.
func TestOverflowVisibleSpansContent(t *testing.T) {
	newFlex := func() *Flex {
		a := &fakeNode{measured: tuiyoga.Size{Width: 40, Height: 1}, view: strings.Repeat("a", 40)}
		return NewFlex(Horizontal, 0, NewElement(a).Shrink(1).Min(30, 0))
	}

	visible := newFlex()
	visible.Overflow = OverflowVisible
	visible.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 20, Height: 5}))
	if w := ansi.StringWidth(visible.Render()); w != 30 {
		t.Fatalf("visible output width = %d, want 30 (content extent)", w)
	}

	clip := newFlex() // zero value: OverflowClip
	clip.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 20, Height: 5}))
	if w := ansi.StringWidth(clip.Render()); w != 20 {
		t.Fatalf("clip output width = %d, want 20 (bound)", w)
	}
}

// Test E: feasible layout — content extent equals the bound.
func TestContentSizeMatchesBoundWhenFeasible(t *testing.T) {
	f := NewFlex(Horizontal, 1,
		NewElement(&fakeNode{measured: tuiyoga.Size{Width: 5, Height: 2}}),
		NewElement(&fakeNode{measured: tuiyoga.Size{Width: 3, Height: 1}}),
	)

	r := f.Layout(0, 0, tuiyoga.Loose(tuiyoga.Size{Width: 40, Height: 10}))

	if got := f.ContentSize(); got != r.Size {
		t.Fatalf("content = %+v, want bound %+v", got, r.Size)
	}
}
