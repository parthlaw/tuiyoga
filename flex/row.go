package flex

import "github.com/parthlaw/tuiyoga"

// Row arranges elements horizontally. Widths are resolved and distributed
// first; heights are then re-measured under the final widths (H = f(W)).
func Row(gap int, elements ...*Element) *Element {
	return NewElement(NewFlex(Horizontal, gap, elements...))
}

// rowGeometry resolves a horizontal flex in five phases:
//
//  1. measure     natural width of each child under loose constraints
//  2. fit         clamp total width (+ gaps) into the constraints
//  3. distribute  grow/shrink widths to consume free space or the deficit
//  4. remeasure   each child's height under its final width (H = f(W))
//  5. arrange     justify along x, align along y
func (f *Flex) rowGeometry(c tuiyoga.Constraints) geometry {
	widths := f.measureWidths(c) // 1
	total := sum(widths...) + f.gapTotal()
	containerW := clamp(total, c.MinSize.Width, c.MaxSize.Width)        // 2
	widths = distribute(f.Children, widths, containerW-total, dimWidth) // 3
	heights := f.measureHeights(widths)                                 // 4
	contentH := maxOf(heights)
	containerH := clamp(contentH, c.MinSize.Height, c.MaxSize.Height)
	return geometry{ // 5
		container: tuiyoga.Size{Width: containerW, Height: containerH},
		content:   tuiyoga.Size{Width: sum(widths...) + f.gapTotal(), Height: contentH},
		rects:     f.arrange(tuiyoga.Size{Width: containerW, Height: containerH}, widths, heights),
	}
}
