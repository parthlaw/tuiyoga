package tuiyoga_test

import (
	"fmt"
	"strings"

	"github.com/parthlaw/tuiyoga"
)

// Static text: already-rendered strings, ANSI-styled or multiline.
func ExampleText() {
	n := tuiyoga.Text("tuiyoga demo")
	fmt.Println(n.Measure(tuiyoga.Loose(tuiyoga.Size{Width: 80, Height: 24})))
	// Output: {12 1}
}

// A live component with a static preferred size and no resize callback —
// e.g. a spinner or a fixed-format status line. The adapter calls View
// fresh on every render, so state changes show through.
func ExampleComponent_static() {
	frames := []string{"⠋", "⠙", "⠹"}
	i := 0
	spinner := &tuiyoga.Component{
		View: func() string {
			f := frames[i%len(frames)]
			i++
			return f + " loading"
		},
		PreferredSize: tuiyoga.Size{Width: 9, Height: 1},
	}
	fmt.Println(spinner.Render())
	fmt.Println(spinner.Render())
	// Output:
	// ⠋ loading
	// ⠙ loading
}

// A component that re-renders at its allocated size: Layout delivers the
// allocation via SetSize before any View call.
func ExampleComponent_setSize() {
	type chart struct {
		width, height int
	}
	c := &chart{}
	node := &tuiyoga.Component{
		View: func() string {
			line := strings.Repeat("█", c.width)
			return strings.Repeat(line+"\n", c.height-1) + line
		},
		PreferredSize: tuiyoga.Size{Width: 10, Height: 4},
		SetSize: func(w, h int) {
			c.width, c.height = w, h
		},
	}
	node.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 6, Height: 2}))
	fmt.Println(node.Render())
	// Output:
	// ██████
	// ██████
}

// Dynamic measurement: height is a function of the constrained width —
// the component reports how tall wrapped content will be, so the parent
// allocates correctly without trial renders.
func ExampleComponent_measureFunc() {
	doc := strings.Repeat("word ", 20) // 100 cells
	node := &tuiyoga.Component{
		View: func() string { return doc },
		MeasureFunc: func(c tuiyoga.Constraints) tuiyoga.Size {
			w := min(c.MaxSize.Width, 100)
			return tuiyoga.Size{Width: w, Height: (100 + w - 1) / w}
		},
	}
	fmt.Println(node.Measure(tuiyoga.Loose(tuiyoga.Size{Width: 50, Height: tuiyoga.Unbounded})))
	fmt.Println(node.Measure(tuiyoga.Loose(tuiyoga.Size{Width: 20, Height: tuiyoga.Unbounded})))
	// Output:
	// {50 2}
	// {20 5}
}
