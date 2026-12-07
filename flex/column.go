package flex

import "github.com/parthlaw/tuiyoga"

// Column arranges elements vertically. Widths are resolved first
// (align-aware); heights are then measured under the allocated widths and
// distributed (H = f(W)).
func Column(gap int, elements ...*Element) *Element {
	return NewElement(NewFlex(Vertical, gap, elements...))
}

// columnGeometry resolves a vertical flex in five phases:
//
//  1. measure     natural width of each child under loose constraints
//  2. fit         clamp the widest child into the constraints
//  3. allocate    each child's width (align-aware: stretch fills)
//  4. remeasure   each child's height under its allocated width (H = f(W))
//  5. distribute  grow/shrink heights to consume free space or the
//     deficit, then arrange: justify along y, align along x
func (f *Flex) columnGeometry(c tuiyoga.Constraints) geometry {
	widths := f.measureWidths(c) // 1
	contentW := maxOf(widths)
	containerW := clamp(contentW, c.MinSize.Width, c.MaxSize.Width) // 2
	for i, e := range f.Children {                                  // 3
		widths[i] = f.allocWidth(e, widths[i], containerW)
	}
	heights := f.measureHeights(widths) // 4
	total := sum(heights...) + f.gapTotal()
	containerH := clamp(total, c.MinSize.Height, c.MaxSize.Height)
	heights = distribute(f.Children, heights, containerH-total, dimHeight) // 5
	return geometry{
		container: tuiyoga.Size{Width: containerW, Height: containerH},
		content:   tuiyoga.Size{Width: contentW, Height: sum(heights...) + f.gapTotal()},
		rects:     f.arrange(tuiyoga.Size{Width: containerW, Height: containerH}, widths, heights),
	}
}

// allocWidth resolves a column child's cross-axis width: stretch fills the
// container, other alignments keep the child's own width.
func (f *Flex) allocWidth(e *Element, own, containerW int) int {
	align := e.LayoutProps.AlignSelf
	if align == AlignInherit {
		align = f.Align
	}
	if align == AlignStretch {
		return containerW
	}
	return min(own, containerW)
}
