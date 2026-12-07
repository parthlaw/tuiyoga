package flex

import "github.com/parthlaw/tuiyoga"

// arrange positions children within the container: justify distributes
// free space along the main axis, align places each child along the cross
// axis. Returns child rects relative to the container origin. This is the
// one place the pipeline thinks in main/cross terms; everything upstream
// works in plain width/height.
func (f *Flex) arrange(container tuiyoga.Size, widths, heights []int) []tuiyoga.Rect {
	n := len(f.Children)
	rects := make([]tuiyoga.Rect, n)
	gap := f.gap()

	main, cross := widths, heights
	containerMain, containerCross := container.Width, container.Height
	if f.Direction == Vertical {
		main, cross = cross, main
		containerMain, containerCross = containerCross, containerMain
	}

	lead, spacing := justify(f.Justify, n, containerMain-(sum(main...)+gap*max(n-1, 0)), gap)
	cursor := lead
	for i, e := range f.Children {
		align := e.LayoutProps.AlignSelf
		if align == AlignInherit {
			align = f.Align
		}
		offset, crossSize := alignOffset(align, containerCross, cross[i])
		rects[i] = makeRect(f.Direction, cursor, max(offset, 0), main[i], crossSize)
		cursor += main[i] + spacing
	}
	return rects
}

// makeRect builds a child rect from main/cross coordinates.
func makeRect(dir Direction, main, cross, mainSize, crossSize int) tuiyoga.Rect {
	if dir == Horizontal {
		return tuiyoga.Rect{X: main, Y: cross, Size: tuiyoga.Size{Width: mainSize, Height: crossSize}}
	}
	return tuiyoga.Rect{X: cross, Y: main, Size: tuiyoga.Size{Width: crossSize, Height: mainSize}}
}

// justify returns the leading offset and inter-item spacing for the given
// free main-axis space. Rounding leftovers collect at the trailing edge.
func justify(j Justify, count, free, gap int) (lead, spacing int) {
	spacing = gap
	if free <= 0 || count == 0 {
		return 0, spacing
	}
	switch j {
	case JustifyCenter:
		lead = free / 2
	case JustifyEnd:
		lead = free
	case JustifySpaceBetween:
		if count > 1 {
			spacing = gap + free/(count-1)
		}
	case JustifySpaceAround:
		unit := free / count
		spacing = gap + unit
		lead = unit / 2
	case JustifySpaceEvenly:
		spacing = gap + free/(count+1)
		lead = free / (count + 1)
	}
	return lead, spacing
}

// alignOffset returns the cross-axis offset and final cross size for a
// child within the container's cross axis.
func alignOffset(al Align, containerCross, childCross int) (offset, size int) {
	childCross = min(childCross, containerCross)
	switch al {
	case AlignCenter:
		return (containerCross - childCross) / 2, childCross
	case AlignEnd:
		return containerCross - childCross, childCross
	case AlignStretch:
		return 0, containerCross
	default: // AlignStart, AlignInherit
		return 0, childCross
	}
}
