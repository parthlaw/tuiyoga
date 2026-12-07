package tuiyoga

// Node is a layout participant.
//
// Measure reports the size the node needs under the supplied constraints
// (see package docs: H = f(W) — content that wraps must re-wrap when the
// constrained width shrinks).
//
// Layout positions the node at (x, y) within constraints c. When c is
// tight (Min == Max) the node must render into exactly that size,
// clipping overflow.
//
// Render produces the node as laid out by the most recent Layout call.
// It is named Render, not View, to stay clear of Bubble Tea's
// tea.Model.View contract — a different caller with different semantics.
type Node interface {
	Measure(Constraints) Size
	Layout(x, y int, c Constraints) Rect
	Render() string
}
