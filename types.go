package tuiyoga

type Size struct {
	Width  int
	Height int
}

// Rect is a positioned rectangle. Layout returns the Rect a node occupies;
// Flex additionally caches child Rects relative to its own origin for
// rendering.
type Rect struct {
	Size Size
	X    int
	Y    int
}
