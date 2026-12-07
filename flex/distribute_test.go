package flex

import (
	"testing"

	"github.com/parthlaw/tuiyoga"
)

func TestGrowDistributesFreeSpace(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(a).Grow(1), NewElement(b).Grow(1))

	f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 30, Height: 5}))

	if a.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 15, Height: 1}) {
		t.Fatalf("a constraints = %+v, want tight 15x1", a.gotC)
	}
	if b.gotC != tuiyoga.Tight(tuiyoga.Size{Width: 15, Height: 1}) {
		t.Fatalf("b constraints = %+v, want tight 15x1", b.gotC)
	}
	if b.rect.X != 15 {
		t.Fatalf("b at x=%d, want 15", b.rect.X)
	}
}

func TestGrowRemainderGoesLeftToRight(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(a).Grow(1), NewElement(b).Grow(1))

	f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 31, Height: 1}))

	// free = 21, shares 10/10, leftover cell goes to the first child.
	if a.gotC.MaxSize.Width != 16 || b.gotC.MaxSize.Width != 15 {
		t.Fatalf("widths = %d/%d, want 16/15", a.gotC.MaxSize.Width, b.gotC.MaxSize.Width)
	}
	if b.rect.X != 16 {
		t.Fatalf("b at x=%d, want 16", b.rect.X)
	}
}

func TestGrowRespectsMaxSize(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 5, Height: 1}}
	f := NewFlex(Horizontal, 0,
		NewElement(a).Grow(1).Max(12, 0),
		NewElement(b).Grow(1),
	)

	f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 30, Height: 1}))

	// a caps at 12 (takes 7 of 20 free); b gets the rest (18).
	if a.gotC.MaxSize.Width != 12 || b.gotC.MaxSize.Width != 18 {
		t.Fatalf("widths = %d/%d, want 12/18", a.gotC.MaxSize.Width, b.gotC.MaxSize.Width)
	}
}

func TestShrinkDistributesDeficit(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 10, Height: 1}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 10, Height: 1}}
	f := NewFlex(Horizontal, 0, NewElement(a).Shrink(1), NewElement(b).Shrink(1))

	f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 14, Height: 1}))

	if a.gotC.MaxSize.Width != 7 || b.gotC.MaxSize.Width != 7 {
		t.Fatalf("widths = %d/%d, want 7/7", a.gotC.MaxSize.Width, b.gotC.MaxSize.Width)
	}
	if b.rect.X != 7 {
		t.Fatalf("b at x=%d, want 7", b.rect.X)
	}
}

func TestShrinkRespectsMinSize(t *testing.T) {
	a := &fakeNode{measured: tuiyoga.Size{Width: 10, Height: 1}}
	b := &fakeNode{measured: tuiyoga.Size{Width: 10, Height: 1}}
	f := NewFlex(Horizontal, 0,
		NewElement(a).Shrink(1).Min(8, 0),
		NewElement(b).Shrink(1),
	)

	f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 14, Height: 1}))

	// a freezes at 8; b absorbs the leftover deficit and ends at 6.
	if a.gotC.MaxSize.Width != 8 || b.gotC.MaxSize.Width != 6 {
		t.Fatalf("widths = %d/%d, want 8/6", a.gotC.MaxSize.Width, b.gotC.MaxSize.Width)
	}
}
