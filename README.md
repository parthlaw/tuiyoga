# tuiyoga

Constraint-based layout for terminal UIs in Go — flexbox semantics, pure Go, framework-agnostic.

[![Go Reference](https://pkg.go.dev/badge/github.com/parthlaw/tuiyoga.svg)](https://pkg.go.dev/github.com/parthlaw/tuiyoga)
[![Go Report Card](https://goreportcard.com/badge/github.com/parthlaw/tuiyoga)](https://goreportcard.com/report/github.com/parthlaw/tuiyoga)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> Flexbox semantics reimplemented in pure Go for the terminal — not a Yoga binding, and not tied to Bubble Tea, Lip Gloss, or any other TUI framework.

## Install

```sh
go get github.com/parthlaw/tuiyoga
```

## Concepts

A `Node` is a rectangular component with three methods:

```go
type Node interface {
	Measure(Constraints) Size        // what size do I need?
	Layout(x, y int, c Constraints) Rect // here is your allocation
	Render() string                  // drawn into exactly that allocation
}
```

Layout runs in two passes:

1. **Measure** — containers offer `Constraints`; nodes report the size they need. Height may depend on the constrained width (`H = f(W)`), so wrapping text reports its height *at that width*.
2. **Layout** — allocations are tight (`Min == Max`) and authoritative: a node renders into exactly its allocated rect, clipping overflow.

Every node emits exactly viewport-sized output, so per-level clipping composes to root-viewport clipping at any nesting depth — overflow can never leak into a sibling's paint area.

## Quick start

```go
package main

import (
	"fmt"

	"github.com/parthlaw/tuiyoga"
	"github.com/parthlaw/tuiyoga/flex"
)

func main() {
	sidebar := flex.NewElement(tuiyoga.Text("menu")).Fixed(6, 0)
	content := flex.NewElement(&tuiyoga.Component{
		View:          func() string { return "hello, terminal" },
		PreferredSize: tuiyoga.Size{Width: 16, Height: 1},
	})

	root := flex.NewFlex(flex.Horizontal, 0, sidebar, content)
	root.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 24, Height: 2}))

	fmt.Println(root.Render())
}
```

## Adapting components

You rarely implement `Node` by hand. The core ships two adapters:

- **`tuiyoga.Text`** — wraps static strings you own (labels, help text). ANSI-styled and multiline content supported.
- **`tuiyoga.Component`** — adapts live components via callbacks: `View` renders fresh every frame, `SetSize` delivers the allocation before rendering, and `MeasureFunc` answers measurement for width-dependent content.

Event routing, commands, and state stay with your application's own architecture — the adapters only manage layout and rendering integration.

## Flex containers

`flex.NewFlex(flex.Horizontal, gap, ...)` and `flex.NewFlex(flex.Vertical, gap, ...)` arrange children along a main axis, with the props you'd expect from flexbox:

```go
flex.NewElement(node).
	Fixed(20, 0).        // fixed width, auto height
	Grow(1).             // share of free space
	Shrink(1).           // shrink weight under pressure
	Basis(10).           // main-axis base size
	Min(5, 1).           // clamp allocated size from below
	Max(40, 0).          // clamp from above (0 = no limit)
	WithAlignSelf(flex.AlignCenter) // override container Align per child
```

Containers support `Justify` (main-axis distribution), `Align` (cross-axis), `Gap`, and wrap-aware re-measurement. When minimum sizes make constraints infeasible, `Flex.ContentSize()` reports the true content extent — the number you need for scrollbars and truncation indicators — and `Flex.Overflow` selects clip vs. visible policy.

## Design contracts

- **Measurement:** `Measure(c).Height` must answer for `c`'s width. The inverse dependency (`W = f(H)`) is not supported.
- **Allocation:** containers pass tight constraints; children clip to their allocation.
- **Composition:** `Composite` renders children into a viewport, clipping each to `rect ∩ viewport`.
- **Extension:** implement `Node` directly for decorator nodes (padding, border) or custom containers. Sub-packages (`flex`, and future `table`/`grid`) import the core, never the reverse.

## Status

Early development (v0.x). The API is settling; breaking changes are possible before v1.0.0.

## License

[MIT](LICENSE)
