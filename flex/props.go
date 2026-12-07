package flex

import "github.com/parthlaw/tuiyoga"

// BasisAuto is the default FlexBasis value: the main-axis base size is
// derived from Props.Size or the child's measured size.
const BasisAuto = 0

// Align controls cross-axis placement of children (container AlignItems or
// per-child AlignSelf).
type Align uint8

const (
	// AlignInherit on a child means "use the container's Align"; on a
	// container it behaves like AlignStart.
	AlignInherit Align = iota
	AlignStart
	AlignCenter
	AlignEnd
	// AlignStretch makes the child fill the container's cross axis.
	AlignStretch
)

// Justify controls distribution of free space along the main axis.
type Justify uint8

const (
	JustifyStart Justify = iota
	JustifyCenter
	JustifyEnd
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

// Overflow controls what a Flex does when its children's allocated size
// exceeds the flex's bound — an infeasible layout, e.g. a child's MinSize
// forcing content wider than the container allows.
type Overflow uint8

const (
	// OverflowClip (the default) clips children at the flex's bound:
	// Render emits exactly bound.W x bound.H cells.
	OverflowClip Overflow = iota
	// OverflowVisible does not clip children: Render spans the content
	// extent (ContentSize), which may exceed the flex's bound. A Clip
	// ancestor still clips this flex's output at its rect, so Visible is
	// observable at the root or under Visible ancestors.
	OverflowVisible
)

// Direction selects the main axis: Horizontal lays children out in a row,
// Vertical in a column.
type Direction uint8

const (
	Horizontal Direction = iota
	Vertical
)

// Props controls how an Element participates in flex tuiyoga.
//
// All zero values are safe defaults: no grow, no shrink, auto basis, no
// fixed size, no min/max limits, inherited alignment.
type Props struct {
	// Size fixes one or both dimensions. Components <= 0 are "auto".
	Size tuiyoga.Size
	// FlexGrow is this child's share of free main-axis space. 0 = don't grow.
	FlexGrow int
	// FlexShrink weights how much this child shrinks (scaled by its base
	// size) when space runs short. 0 = never shrink.
	FlexShrink int
	// FlexBasis > 0 overrides the main-axis base size; BasisAuto derives it.
	FlexBasis int
	// MinSize and MaxSize clamp the child's final allocated size.
	// MaxSize components <= 0 mean "no limit".
	MinSize tuiyoga.Size
	MaxSize tuiyoga.Size
	// AlignSelf overrides the container's Align for this child.
	AlignSelf Align
}
