package tuiyoga

import "math"

// Unbounded marks an axis with no upper size limit.
const Unbounded = math.MaxInt32

// Constraints bounds the size a node may take. MaxSize components <= 0 are
// treated as Unbounded. At the root of a layout tree, pass the available
// terminal size.
type Constraints struct {
	MinSize Size
	MaxSize Size
}

// Tight forces an exact size: Min == Max == s.
func Tight(s Size) Constraints {
	return Constraints{MinSize: s, MaxSize: s}
}

// Loose allows any size from zero up to max.
func Loose(max Size) Constraints {
	return Constraints{MaxSize: max}
}

// Clamp restricts s to the constraint range.
func (c Constraints) Clamp(s Size) Size {
	return Size{
		Width:  clamp(s.Width, c.MinSize.Width, c.MaxSize.Width),
		Height: clamp(s.Height, c.MinSize.Height, c.MaxSize.Height),
	}
}
