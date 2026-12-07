package flex

import (
	"testing"

	"github.com/parthlaw/tuiyoga"
)

func TestJustify(t *testing.T) {
	cases := []struct {
		name    string
		justify Justify
		wantX   [2]int
	}{
		{"start", JustifyStart, [2]int{0, 4}},
		{"center", JustifyCenter, [2]int{6, 10}},
		{"end", JustifyEnd, [2]int{12, 16}},
		{"space-between", JustifySpaceBetween, [2]int{0, 16}},
		{"space-around", JustifySpaceAround, [2]int{3, 13}},
		{"space-evenly", JustifySpaceEvenly, [2]int{4, 12}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := &fakeNode{measured: tuiyoga.Size{Width: 4, Height: 1}}
			b := &fakeNode{measured: tuiyoga.Size{Width: 4, Height: 1}}
			f := NewFlex(Horizontal, 0, NewElement(a), NewElement(b))
			f.Justify = tc.justify

			f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 1}))

			if a.rect.X != tc.wantX[0] || b.rect.X != tc.wantX[1] {
				t.Fatalf("x positions = %d/%d, want %d/%d",
					a.rect.X, b.rect.X, tc.wantX[0], tc.wantX[1])
			}
		})
	}
}

func TestAlign(t *testing.T) {
	cases := []struct {
		name       string
		container  Align
		self       Align
		wantY      int
		wantHeight int
	}{
		{"inherit", AlignInherit, AlignInherit, 0, 2},
		{"start", AlignStart, AlignInherit, 0, 2},
		{"center", AlignCenter, AlignInherit, 2, 2},
		{"end", AlignEnd, AlignInherit, 4, 2},
		{"stretch", AlignStretch, AlignInherit, 0, 6},
		{"self overrides container", AlignCenter, AlignEnd, 4, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := &fakeNode{measured: tuiyoga.Size{Width: 4, Height: 2}}
			f := NewFlex(Horizontal, 0, NewElement(a).WithAlignSelf(tc.self))
			f.Align = tc.container

			f.Layout(0, 0, tuiyoga.Tight(tuiyoga.Size{Width: 20, Height: 6}))

			if a.rect.Y != tc.wantY || a.gotC.MaxSize.Height != tc.wantHeight {
				t.Fatalf("y=%d h=%d, want y=%d h=%d",
					a.rect.Y, a.gotC.MaxSize.Height, tc.wantY, tc.wantHeight)
			}
		})
	}
}
