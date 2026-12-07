package flex

import "github.com/parthlaw/tuiyoga"

// Element wraps a tuiyoga.Node with the item props a flex container uses
// to place it. The props describe the parent-child slot — how the parent
// flex should size and position this child — and are consumed only by the
// parent's pipeline; the wrapped Node never reads them.
type Element struct {
	Node        tuiyoga.Node
	LayoutProps Props
}

func NewElement(node tuiyoga.Node) *Element {
	return &Element{
		Node: node,
	}
}

// Grow sets FlexGrow: the child's share of free main-axis space.
func (e *Element) Grow(n int) *Element {
	e.LayoutProps.FlexGrow = n
	return e
}

// Shrink sets FlexShrink: how much the child shrinks under pressure.
func (e *Element) Shrink(n int) *Element {
	e.LayoutProps.FlexShrink = n
	return e
}

// Basis sets FlexBasis: the main-axis base size, overriding measurement.
func (e *Element) Basis(n int) *Element {
	e.LayoutProps.FlexBasis = n
	return e
}

// Fixed pins both dimensions, overriding measurement.
func (e *Element) Fixed(w, h int) *Element {
	e.LayoutProps.Size = tuiyoga.Size{Width: w, Height: h}
	return e
}

// Min clamps the child's final size from below.
func (e *Element) Min(w, h int) *Element {
	e.LayoutProps.MinSize = tuiyoga.Size{Width: w, Height: h}
	return e
}

// Max clamps the child's final size from above.
func (e *Element) Max(w, h int) *Element {
	e.LayoutProps.MaxSize = tuiyoga.Size{Width: w, Height: h}
	return e
}

// WithAlignSelf overrides the container's cross-axis alignment for this child.
func (e *Element) WithAlignSelf(a Align) *Element {
	e.LayoutProps.AlignSelf = a
	return e
}
