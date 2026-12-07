package flex

import "github.com/parthlaw/tuiyoga"

// clamp constrains v to [min, max]. max <= 0 means "no limit".
func clamp(v, min, max int) int {
	if max <= 0 {
		max = tuiyoga.Unbounded
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func sum(values ...int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

// maxOf returns the largest value, or 0 for an empty slice.
func maxOf(values []int) int {
	m := 0
	for _, v := range values {
		m = max(m, v)
	}
	return m
}
