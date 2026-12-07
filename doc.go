// Package tuiyoga provides the core contracts and primitives for
// constraint-based TUI layout: the Node interface, geometry types
// (Size, Rect), Constraints, and a viewport-explicit compositor.
//
// Concrete layout algorithms live in sub-packages (flex, and in future
// table/grid/...). A sub-package imports this core, never the reverse —
// the core knows nothing about any container family.
//
// # The Node interface
//
// A Node is a rectangular component: it reports its size under
// constraints (Measure), accepts an allocated rect (Layout), and renders
// itself into exactly that allocation (Render).
//
// # Measurement contract
//
// Constraints express what a container offers a child. Measure must
// answer for the given constraints, not an intrinsic size: when width is
// constrained, a node whose height depends on width (e.g. wrapping text)
// must report the height it needs AT that width. Formally: height is a
// function of width — H = f(W) — and Measure(c).Height must equal f(c's
// width). Layout engines rely on this to re-measure heights under final
// widths. The inverse dependency — W = f(H) — is not supported.
//
// # Allocation contract
//
// Containers pass tight constraints (Min == Max == allocation) to
// children in Layout. Allocations are authoritative: a node must render
// into exactly its allocated size, clipping overflow.
//
// # Composition contract
//
// Composite renders child views into a viewport, clipping every child to
// rect ∩ viewport. Because every node emits exactly viewport-sized
// output, per-level clipping composes to root-viewport clipping by
// induction: overflow can never reach a sibling's paint area, at any
// depth.
//
// # Leaf nodes
//
// The core ships two adapters so components can participate in layout
// without implementing Node. Text wraps static strings you own (labels,
// help text) — a snapshot, measured by line analysis. Component adapts
// live components via callbacks: ViewFunc renders fresh every frame,
// SetSize delivers the allocation before rendering, and MeasureFunc (or
// PreferredSize) answers measurement. Neither adapter owns event
// routing, commands, or component state — those stay with the
// application's own architecture.
//
// For behavior beyond the adapters — decorator nodes, custom containers —
// implement Node directly; it is the package's extension point.
package tuiyoga
