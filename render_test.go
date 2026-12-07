package tuiyoga

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCompositePadsAndTruncates(t *testing.T) {
	bound := Size{10, 1}
	rects := []Rect{
		{X: 0, Y: 0, Size: Size{3, 1}},
		{X: 5, Y: 0, Size: Size{2, 1}},
	}
	views := []string{"abc", "xyz"}

	got := Composite(bound, rects, views)
	want := "abc  xy   "
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompositeStacksRows(t *testing.T) {
	bound := Size{4, 3}
	rects := []Rect{
		{X: 0, Y: 0, Size: Size{4, 2}},
		{X: 0, Y: 2, Size: Size{4, 1}},
	}
	views := []string{"ab\ncd", "ef"}

	got := Composite(bound, rects, views)
	want := "ab  \ncd  \nef  "
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompositeClipsOverflow(t *testing.T) {
	bound := Size{2, 1}
	rects := []Rect{
		{X: 0, Y: 0, Size: Size{4, 3}},
	}
	views := []string{"abcd\nefgh\nijkl"}

	got := Composite(bound, rects, views)
	want := "ab"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCompositeWideRunes(t *testing.T) {
	bound := Size{4, 1}
	rects := []Rect{{X: 0, Y: 0, Size: Size{4, 1}}}
	views := []string{"你好"}

	got := Composite(bound, rects, views)
	if w := ansi.StringWidth(got); w != 4 {
		t.Fatalf("width = %d, want 4 (got %q)", w, got)
	}
}

func TestCompositeEmpty(t *testing.T) {
	if got := Composite(Size{}, nil, nil); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}
