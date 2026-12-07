package tuiyoga

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// text is a static leaf node: an already-rendered string, possibly
// ANSI-styled and multiline. Measurement is pure line analysis — widest
// line by cell width, height by line count — and rendering returns the
// string as-is; the parent's Composite clips and pads it to the rect.
type text struct {
	content string
	rect    Rect
}

// Text wraps static content as a Node. Use it for strings you own —
// labels, headers, help text. For live components that must re-render at
// their allocated size or after state changes, use Component instead:
// Text captures a snapshot and never re-measures against new content.
func Text(s string) Node {
	return &text{content: s}
}

func (t *text) Measure(c Constraints) Size {
	w, h := 0, 0
	for line := range strings.Lines(t.content) {
		line = strings.TrimSuffix(line, "\n")
		w = max(w, ansi.StringWidth(line))
		h++
	}
	return c.Clamp(Size{Width: w, Height: h})
}

func (t *text) Layout(x, y int, c Constraints) Rect {
	t.rect = Rect{X: x, Y: y, Size: c.MaxSize}
	return t.rect
}

func (t *text) Render() string { return t.content }
