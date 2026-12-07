package tuiyoga

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTextMeasuresPlainAndMultiline(t *testing.T) {
	n := Text("hello\nhi")

	got := n.Measure(Loose(Size{Width: 80, Height: 24}))

	if want := (Size{Width: 5, Height: 2}); got != want {
		t.Fatalf("Measure = %+v, want %+v", got, want)
	}
}

func TestTextMeasuresANSIByCellWidth(t *testing.T) {
	styled := "\x1b[1;31mhello\x1b[0m" // bold red "hello": 5 cells
	n := Text(styled)

	got := n.Measure(Loose(Size{Width: 80, Height: 24}))

	if want := (Size{Width: 5, Height: 1}); got != want {
		t.Fatalf("Measure = %+v, want %+v (ANSI must not count toward width)", got, want)
	}
	if n.Render() != styled {
		t.Fatalf("View = %q, want the string unchanged", n.Render())
	}
}

func TestTextMeasureClampsToConstraints(t *testing.T) {
	n := Text("hello world")

	if got := n.Measure(Tight(Size{Width: 4, Height: 1})); got != (Size{Width: 4, Height: 1}) {
		t.Fatalf("tight: Measure = %+v, want {4 1}", got)
	}
	if got := n.Measure(Loose(Size{Width: 5, Height: 1})); got != (Size{Width: 5, Height: 1}) {
		t.Fatalf("loose: Measure = %+v, want {5 1}", got)
	}
}

func TestTextLayoutStoresRect(t *testing.T) {
	n := Text("x")
	r := n.Layout(3, 4, Tight(Size{Width: 5, Height: 2}))
	if r != (Rect{X: 3, Y: 4, Size: Size{Width: 5, Height: 2}}) {
		t.Fatalf("Layout rect = %+v, want {3 4 {5 2}}", r)
	}
}

func TestTextEmptyString(t *testing.T) {
	n := Text("")
	if got := n.Measure(Loose(Size{Width: 10, Height: 10})); got != (Size{}) {
		t.Fatalf("Measure = %+v, want zero", got)
	}
}

func TestTextHandlesWideRunes(t *testing.T) {
	n := Text("你好") // two wide runes: 4 cells
	if got := n.Measure(Loose(Size{Width: 80, Height: 24})); got != (Size{Width: 4, Height: 1}) {
		t.Fatalf("Measure = %+v, want {4 1}", got)
	}
	if w := ansi.StringWidth(n.Render()); w != 4 {
		t.Fatalf("view width = %d, want 4", w)
	}
}
