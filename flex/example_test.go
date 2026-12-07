package flex_test

import (
	"fmt"
	"strings"

	"github.com/parthlaw/tuiyoga"
	"github.com/parthlaw/tuiyoga/flex"
)

// A viewport-shaped component (the same pattern Bubbles components use:
// width/height fields + View) wrapped in the generic adapter, growing in
// a row next to a fixed-width sidebar. No Bubbles-specific adapter is
// needed — field assignment in SetSize covers it.
//
// The viewport has no intrinsic size of its own: it takes whatever the
// row gives it. Declaring Grow tells the engine it wants leftover space;
// before the first Layout its width is 0, so View renders empty.
func ExampleComponent_viewport() {
	type viewport struct {
		width, height int
		content       []string
	}
	vp := &viewport{content: []string{"line one", "line two", "line three", "line four"}}

	vpNode := &tuiyoga.Component{
		View: func() string {
			var b strings.Builder
			for i := 0; i < vp.height && i < len(vp.content); i++ {
				line := vp.content[i]
				if len(line) > vp.width {
					line = line[:vp.width]
				}
				b.WriteString(line)
				if i < vp.height-1 {
					b.WriteByte('\n')
				}
			}
			return b.String()
		},
		SetSize: func(w, h int) { vp.width, vp.height = w, h },
	}

	root := flex.NewFlex(flex.Horizontal, 1,
		flex.NewElement(tuiyoga.Text("menu")).Fixed(6, 0), // fixed sidebar
		flex.NewElement(vpNode).Grow(1).Fixed(0, 2),       // fills remaining width
	)
	root.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 2}))
	// The compositor pads every row to the row's full width; trim for
	// display.
	for _, line := range strings.Split(root.Render(), "\n") {
		fmt.Println(strings.TrimRight(line, " "))
	}
	// Output:
	// menu   line one
	//        line two
}

// Terminal resize: re-running Layout with the new size redelivers the
// allocation through SetSize, and the next View renders at the new size.
// Grow makes the panel absorb all width left after the divider; Fixed
// pins its height to one row (a row assigns cross-axis height from
// measurement alone, so a zero-measured child would get height 0).
func ExampleComponent_resize() {
	type panel struct {
		width, height int
	}
	p := &panel{}
	node := &tuiyoga.Component{
		View: func() string {
			var b strings.Builder
			for i := 0; i < p.height; i++ {
				b.WriteString(strings.Repeat("=", p.width))
				if i < p.height-1 {
					b.WriteByte('\n')
				}
			}
			return b.String()
		},
		SetSize: func(w, h int) { p.width, p.height = w, h },
	}

	root := flex.NewFlex(flex.Horizontal, 0,
		flex.NewElement(tuiyoga.Text("|")).Fixed(1, 0),
		flex.NewElement(node).Grow(1).Fixed(0, 1),
	)

	root.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 11, Height: 1}))
	fmt.Println(root.Render())

	// The terminal shrinks; the app re-lays out the retained tree.
	root.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 6, Height: 1}))
	fmt.Println(root.Render())
	// Output:
	// |==========
	// |=====
}
