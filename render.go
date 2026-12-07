package tuiyoga

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Composite renders child views into a viewport box at the given rects
// (relative to the viewport origin). Each child view is ANSI-aware
// truncated and space-padded to its rect intersected with the viewport:
// visible = rect ∩ viewport. The result always has viewport.Height lines,
// each viewport.Width cells wide (excluding ANSI sequences). Because every
// caller emits exactly viewport-sized output, per-level clipping composes
// to root-viewport clipping by induction: a child's overflow can never
// reach a sibling's paint area, at any depth.
//
// Composite is the render primitive for any container: pass the
// container's viewport, the child rects it arranged, and the child views.
// Rects must not overlap.
func Composite(viewport Size, rects []Rect, views []string) string {
	if viewport.Width <= 0 || viewport.Height <= 0 {
		return ""
	}
	childLines := make([][]string, len(views))
	for i, v := range views {
		childLines[i] = strings.Split(v, "\n")
	}
	var b strings.Builder
	for row := 0; row < viewport.Height; row++ {
		b.WriteString(compositeRow(row, viewport.Width, rects, childLines))
		if row < viewport.Height-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// compositeRow builds a single output row by concatenating the segments of
// every child rect covering that row, in order. Child rects never overlap,
// so a row cursor is sufficient.
func compositeRow(row, width int, rects []Rect, childLines [][]string) string {
	var b strings.Builder
	cursor := 0
	for i, r := range rects {
		if cursor >= width {
			break
		}
		if row < r.Y || row >= r.Y+r.Size.Height || r.X >= width {
			continue
		}
		if r.X > cursor {
			b.WriteString(strings.Repeat(" ", r.X-cursor))
			cursor = r.X
		}
		w := min(r.X+r.Size.Width, width) - cursor
		if w <= 0 {
			continue
		}
		b.WriteString(segmentAt(childLines[i], row-r.Y, w))
		cursor += w
	}
	if cursor < width {
		b.WriteString(strings.Repeat(" ", width-cursor))
	}
	return b.String()
}

// segmentAt extracts line li of a child view, ANSI-aware truncated to width
// w and space-padded to fill it.
func segmentAt(lines []string, li, w int) string {
	var seg string
	if li < len(lines) {
		seg = lines[li]
	}
	seg = ansi.Truncate(seg, w, "")
	if sw := ansi.StringWidth(seg); sw < w {
		seg += strings.Repeat(" ", w-sw)
	}
	return seg
}
