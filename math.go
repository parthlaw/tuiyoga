package tuiyoga

// clamp constrains v to [min, max]. max <= 0 means "no limit".
func clamp(v, min, max int) int {
	if max <= 0 {
		max = Unbounded
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
