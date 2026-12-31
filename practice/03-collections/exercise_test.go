package collections

import (
	"slices"
	"testing"
)

func TestUnique(t *testing.T) {
	for _, tc := range []struct {
		nums []int
		want []int
	}{
		{nil, nil},
		{[]int{}, []int{}},
		{[]int{3, 1, 3, 2, 1}, []int{3, 1, 2}},
		{[]int{0, 0, 0}, []int{0}},
		{[]int{-1, 0, -1, 2, 0}, []int{-1, 0, 2}},
		{[]int{4, 2, 1}, []int{4, 2, 1}},
	} {
		input := slices.Clone(tc.nums)
		if got := Unique(input); !slices.Equal(got, tc.want) {
			t.Errorf("Unique(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}

func TestFirstUniqueRune(t *testing.T) {
	for _, tc := range []struct {
		text string
		want rune
		ok   bool
	}{
		{"", 0, false},
		{"aabb", 0, false},
		{"abac", 'b', true},
		{"好a好b", 'a', true},
		{"你我你他", '我', true},
		{"🙂🙂🚀", '🚀', true},
		{"aA", 'a', true},
		{"a a", ' ', true},
		{"\x00aa", 0, true},
	} {
		got, ok := FirstUniqueRune(tc.text)
		if got != tc.want || ok != tc.ok {
			t.Errorf("FirstUniqueRune(%q) = (%q, %t), want (%q, %t)", tc.text, got, ok, tc.want, tc.ok)
		}
	}
}
