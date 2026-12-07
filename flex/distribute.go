package flex

import "github.com/parthlaw/tuiyoga"

// dim selects one dimension of sizes and limits: width or height.
type dim bool

const (
	dimWidth  dim = false
	dimHeight dim = true
)

func (d dim) of(s tuiyoga.Size) int {
	if d == dimWidth {
		return s.Width
	}
	return s.Height
}

// distribute adjusts base sizes along one dimension to consume free space
// using grow/shrink factors, honoring per-child min/max limits.
func distribute(children []*Element, bases []int, free int, d dim) []int {
	out := make([]int, len(bases))
	copy(out, bases)
	if free > 0 {
		grow(children, out, free, d)
	} else if free < 0 {
		shrink(children, out, -free, d)
	}
	return out
}

// grow distributes free space proportionally to FlexGrow factors.
// Rounding leftovers are handed out one cell at a time, left to right.
func grow(children []*Element, sizes []int, free int, d dim) {
	total := 0
	for _, ch := range children {
		if g := ch.LayoutProps.FlexGrow; g > 0 {
			total += g
		}
	}
	if total == 0 {
		return
	}
	remainder := free
	for i, ch := range children {
		g := ch.LayoutProps.FlexGrow
		if g <= 0 {
			continue
		}
		share := free * g / total
		if max := d.of(ch.LayoutProps.MaxSize); max > 0 && sizes[i]+share > max {
			share = max - sizes[i]
		}
		share = max(share, 0)
		sizes[i] += share
		remainder -= share
	}
	for remainder > 0 {
		progress := false
		for i, ch := range children {
			if remainder == 0 {
				break
			}
			if ch.LayoutProps.FlexGrow <= 0 {
				continue
			}
			if max := d.of(ch.LayoutProps.MaxSize); max > 0 && sizes[i] >= max {
				continue
			}
			sizes[i]++
			remainder--
			progress = true
		}
		if !progress {
			return
		}
	}
}

// shrink removes deficit proportionally to FlexShrink scaled by base size
// (CSS "scaled flex shrink factor"). Children that hit their min size are
// frozen and the leftover deficit is redistributed among the rest.
func shrink(children []*Element, sizes []int, deficit int, d dim) {
	active := make([]bool, len(children))
	for i, ch := range children {
		active[i] = ch.LayoutProps.FlexShrink > 0
	}
	for deficit > 0 {
		totalScaled := 0
		for i, ch := range children {
			if active[i] {
				totalScaled += ch.LayoutProps.FlexShrink * sizes[i]
			}
		}
		if totalScaled == 0 {
			return
		}
		shares := make([]int, len(children))
		used := 0
		for i, ch := range children {
			if !active[i] {
				continue
			}
			shares[i] = deficit * ch.LayoutProps.FlexShrink * sizes[i] / totalScaled
			used += shares[i]
		}
		// Hand out rounding leftovers one cell at a time, left to right.
		for i := 0; used < deficit && i < len(children); i++ {
			if active[i] {
				shares[i]++
				used++
			}
		}
		froze := false
		for i, ch := range children {
			if !active[i] || shares[i] == 0 {
				continue
			}
			min := d.of(ch.LayoutProps.MinSize)
			if target := sizes[i] - shares[i]; target < min {
				deficit -= sizes[i] - min
				sizes[i] = min
				active[i] = false
				froze = true
			} else {
				sizes[i] = target
				deficit -= shares[i]
			}
		}
		if !froze {
			return
		}
	}
}
