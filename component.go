package tuiyoga

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Component adapts any view-producing component into a Node via
// callbacks, so components can participate in layout without implementing
// the Node interface. It manages layout and rendering integration only:
// event routing, commands, and component state updates stay with the
// application's own architecture.
//
// The zero value is not useful; View is required. All callbacks may be
// called multiple times per frame and must be idempotent — the engine may
// re-run Measure and Layout on every render (e.g. on terminal resize).
//
// The adapter works whether the app rebuilds its layout tree every frame
// or retains it: the tree holds references to the callbacks, never
// rendered output, so renders are always fresh.
type Component struct {
	// View produces the component's current output — typically assigned
	// from a component's own View method. Called fresh at every Render,
	// after Layout, so the component has already received its allocated
	// size via SetSize. The parent's compositor clips and pads the output
	// to the allocated rect; ANSI-styled and multiline content is
	// supported.
	View func() string

	// PreferredSize is the component's static preferred size. Used when
	// MeasureFunc is nil. The zero value derives the size by rendering
	// View and measuring it — see Measure for the cost.
	PreferredSize Size

	// MeasureFunc answers Measure dynamically, e.g. for components whose
	// height depends on the constrained width (H = f(W)). It receives the
	// constraints and returns the preferred size under them; the adapter
	// clamps the result. When set, it overrides PreferredSize. It must
	// not mutate component state.
	MeasureFunc func(Constraints) Size

	// SetSize, when non-nil, is invoked by Layout with the final
	// allocated width and height — before any Render call — so
	// width/height-dependent components can re-render at their real
	// size. It may run repeatedly (e.g. on every resize) and must be
	// idempotent.
	SetSize func(w, h int)

	rect Rect
}

var _ Node = (*Component)(nil)

// Measure reports the component's preferred size under the constraints.
// Precedence: MeasureFunc, then PreferredSize, then a render-and-measure
// fallback. The fallback renders View once per Measure (up to twice per
// layout per nesting level) and cannot express width-dependent height —
// set MeasureFunc for such components. Measure never calls SetSize and
// never mutates component state.
func (c *Component) Measure(con Constraints) Size {
	if c.MeasureFunc != nil {
		return con.Clamp(c.MeasureFunc(con))
	}
	if c.PreferredSize != (Size{}) {
		return con.Clamp(c.PreferredSize)
	}
	v := c.View()
	w, h := 0, 0
	for line := range strings.Lines(v) {
		line = strings.TrimSuffix(line, "\n")
		w = max(w, ansi.StringWidth(line))
		h++
	}
	return con.Clamp(Size{Width: w, Height: h})
}

// Layout records the allocated rect and delivers the allocation to the
// component via SetSize. The constraints are tight (Min == Max ==
// allocation) per the engine's allocation contract.
func (c *Component) Layout(x, y int, con Constraints) Rect {
	c.rect = Rect{X: x, Y: y, Size: con.MaxSize}
	if c.SetSize != nil {
		c.SetSize(con.MaxSize.Width, con.MaxSize.Height)
	}
	return c.rect
}

// Render returns the component's current output, fresh on every call.
func (c *Component) Render() string {
	return c.View()
}
