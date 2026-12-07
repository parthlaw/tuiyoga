// Package flex implements a flexbox-inspired layout container on top of
// the tuiyoga core: a Flex arranges child Elements along a main axis
// (rows or columns), distributing free space via grow/shrink factors.
//
// # The layout algorithm
//
// Widths are resolved first: each child's base width comes from its
// FlexBasis, fixed size, or natural measurement; free main-axis space is
// distributed via FlexGrow/FlexShrink; heights are then (re-)measured
// under the final widths (H = f(W) — see the tuiyoga package's
// measurement contract) and children are positioned with Justify/Align.
//
// # Allocation
//
// Layout passes tight constraints (Min == Max == allocation) to
// children. Allocations are authoritative: children must render into
// exactly the allocated size, clipping overflow.
//
// # Overflow
//
// When minimum sizes make the constraints infeasible, allocated geometry
// can exceed a flex's bound. Allocations stay authoritative, but the
// compositor clips output to the flex's viewport — see the tuiyoga
// package's composition contract. The content extent is reported via
// Flex.ContentSize; ContentSize()-bound is the overflow, the number
// needed for scrollbars and truncation indicators. Flex.Overflow selects
// the policy: OverflowClip (default) clips at the bound;
// OverflowVisible lets the flex's own output span the content extent (a
// Clip ancestor still clips it at the flex's rect).
//
// # Extension points
//
// Any tuiyoga.Node can be a child: leaf components (text, tables),
// decorator nodes (padding, border), or other containers — including
// Flex itself, which is how nesting works.
package flex

import "github.com/parthlaw/tuiyoga"

// Flex is a flexbox-inspired container. Resolving a flex produces a
// geometry (see geometry.go): widths are resolved first, then heights are
// (re-)measured under final widths (H = f(W)); free main-axis space is
// distributed via FlexGrow/FlexShrink and children are positioned with
// Justify/Align. Layout then applies the geometry, giving each child tight
// constraints matching its allocation.
type Flex struct {
	Direction Direction
	// Justify distributes free space along the main axis.
	Justify Justify
	// Align places children along the cross axis (AlignInherit = start).
	Align    Align
	Gap      int
	Children []*Element
	// Overflow selects the policy for infeasible layouts, where child
	// allocations exceed the container. Zero value: OverflowClip.
	Overflow Overflow

	last *geometry // result of the most recent Layout
}

var _ tuiyoga.Node = (*Flex)(nil)

func NewFlex(direction Direction, gap int, children ...*Element) *Flex {
	return &Flex{
		Direction: direction,
		Gap:       gap,
		Children:  children,
	}
}

// Measure reports the size the flex needs under the supplied constraints.
// It is a pure query — a dry-run of the layout pipeline with no side
// effects — so dependent heights are reported correctly, e.g. wrapped text
// under a narrow width.
func (f *Flex) Measure(c tuiyoga.Constraints) tuiyoga.Size {
	return f.computeGeometry(c).container
}

// Layout positions all children and returns the rect the flex occupies.
// Children receive tight constraints matching their allocated size, so the
// allocation computed here is authoritative.
func (f *Flex) Layout(x, y int, c tuiyoga.Constraints) tuiyoga.Rect {
	g := f.computeGeometry(c)
	f.last = &g
	f.apply(x, y, g)
	return tuiyoga.Rect{X: x, Y: y, Size: g.container}
}

// ContentSize reports the extent of the flex's content as computed by the
// last Layout call. It exceeds the returned rect size on any axis where
// the layout was infeasible (e.g. a child's MinSize forced content past
// the container). ContentSize()-bound is the overflow — the number needed
// for scrollbars and truncation indicators. Zero before the first Layout.
func (f *Flex) ContentSize() tuiyoga.Size {
	if f.last == nil {
		return tuiyoga.Size{}
	}
	return f.last.content
}

// Render composites child views at the rects assigned by the last Layout
// call. It returns "" if Layout has not run yet. Under OverflowClip (the
// default) the output spans exactly the container; under OverflowVisible
// it spans the content extent instead.
func (f *Flex) Render() string {
	if f.last == nil {
		return ""
	}
	views := make([]string, len(f.Children))
	for i, e := range f.Children {
		views[i] = e.Node.Render()
	}
	viewport := f.last.container
	if f.Overflow == OverflowVisible {
		viewport = f.last.content
	}
	return tuiyoga.Composite(viewport, f.last.rects, views)
}

// apply lays each child out at its arranged position with tight
// constraints equal to its allocation — the only side effect of Layout.
func (f *Flex) apply(x, y int, g geometry) {
	for i, e := range f.Children {
		r := g.rects[i]
		e.Node.Layout(x+r.X, y+r.Y, tuiyoga.Tight(r.Size))
	}
}

// gap returns the inter-child gap, clamped to be non-negative.
func (f *Flex) gap() int {
	return max(f.Gap, 0)
}

// gapTotal returns the total space consumed by inter-child gaps.
func (f *Flex) gapTotal() int {
	return f.gap() * max(len(f.Children)-1, 0)
}
