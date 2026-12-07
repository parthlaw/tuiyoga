package flex

import "github.com/parthlaw/tuiyoga"

// geometry is the complete geometric result of resolving a flex against
// constraints: the container size, the content extent, and every child's
// rect. Pure data — computing it has no side effects.
type geometry struct {
	container tuiyoga.Size   // final clamped size (the "bound")
	content   tuiyoga.Size   // content extent; exceeds container per axis on overflow
	rects     []tuiyoga.Rect // child positions, relative to the container origin
}

// computeGeometry resolves the flex against constraints. The phase order
// differs per direction, encoding H = f(W) — see rowGeometry and
// columnGeometry.
func (f *Flex) computeGeometry(c tuiyoga.Constraints) geometry {
	if f.Direction == Horizontal {
		return f.rowGeometry(c)
	}
	return f.columnGeometry(c)
}

// measureWidths resolves each child's base width. Children whose width is
// fixed by props (or basis, for rows) skip measurement entirely.
func (f *Flex) measureWidths(c tuiyoga.Constraints) []int {
	widths := make([]int, len(f.Children))
	for i, e := range f.Children {
		natural := tuiyoga.Size{}
		if !hasFixedWidth(e, f.Direction) {
			natural = e.Node.Measure(tuiyoga.Loose(c.MaxSize))
		}
		widths[i] = resolveWidth(e, natural, f.Direction)
	}
	return widths
}

// measureHeights resolves each child's height under its final allocated
// width (H = f(W)). Children with a props- or basis-fixed height are never
// re-measured.
func (f *Flex) measureHeights(widths []int) []int {
	heights := make([]int, len(f.Children))
	for i, e := range f.Children {
		heights[i] = resolveHeight(e, widths[i], f.Direction)
	}
	return heights
}

// resolveWidth resolves a child's base width. Precedence: FlexBasis (rows
// only) -> Props.Size.Width -> natural measurement. Clamped to the child's
// own min/max width.
func resolveWidth(e *Element, natural tuiyoga.Size, dir Direction) int {
	p := e.LayoutProps
	w := 0
	if dir == Horizontal {
		w = p.FlexBasis
	}
	if w <= 0 {
		w = p.Size.Width
	}
	if w <= 0 {
		w = natural.Width
	}
	return clamp(w, p.MinSize.Width, p.MaxSize.Width)
}

// resolveHeight resolves a child's height. Precedence: FlexBasis (columns
// only) -> Props.Size.Height -> re-measurement under the final allocated
// width (H = f(W)). Clamped to the child's own min/max height.
func resolveHeight(e *Element, width int, dir Direction) int {
	p := e.LayoutProps
	h := 0
	if dir == Vertical {
		h = p.FlexBasis
	}
	if h <= 0 {
		h = p.Size.Height
	}
	if h <= 0 {
		h = e.Node.Measure(tuiyoga.Loose(tuiyoga.Size{Width: width, Height: tuiyoga.Unbounded})).Height
	}
	return clamp(h, p.MinSize.Height, p.MaxSize.Height)
}

// hasFixedWidth reports whether a child's width is known from props alone,
// without measuring.
func hasFixedWidth(e *Element, dir Direction) bool {
	p := e.LayoutProps
	return p.Size.Width > 0 || (dir == Horizontal && p.FlexBasis > 0)
}
