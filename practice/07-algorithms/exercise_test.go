package algorithms

import (
	"slices"
	"testing"
)

func TestFirstIndex(t *testing.T) {
	for _, tc := range []struct {
		nums   []int
		target int
		want   int
	}{
		{nil, 1, -1},
		{[]int{7}, 7, 0},
		{[]int{7}, 8, -1},
		{[]int{1, 3, 3, 3, 5}, 3, 1},
		{[]int{1, 3, 3, 3, 5}, 4, -1},
		{[]int{2, 2, 2, 2}, 2, 0},
		{[]int{-4, -2, 0, 6}, 6, 3},
		{[]int{-4, -2, 0, 6}, -5, -1},
		{[]int{-4, -2, 0, 6}, 7, -1},
	} {
		input := slices.Clone(tc.nums)
		if got := FirstIndex(input, tc.target); got != tc.want {
			t.Errorf("FirstIndex(%v, %d) = %d, want %d", tc.nums, tc.target, got, tc.want)
		}
		if !slices.Equal(input, tc.nums) {
			t.Errorf("FirstIndex 修改了输入 %v，得到 %v", tc.nums, input)
		}
	}
}

func TestDeduplicate(t *testing.T) {
	for _, tc := range []struct {
		nums []int
		want []int
	}{
		{nil, nil},
		{[]int{}, []int{}},
		{[]int{7}, []int{7}},
		{[]int{2, 2, 2}, []int{2}},
		{[]int{1, 1, 2, 2, 2, 5}, []int{1, 2, 5}},
		{[]int{-4, -2, 0, 6}, []int{-4, -2, 0, 6}},
		{[]int{-1, -1, 0, 2, 2}, []int{-1, 0, 2}},
	} {
		input := slices.Clone(tc.nums)
		k := Deduplicate(input)
		if k != len(tc.want) || !slices.Equal(input[:k], tc.want) {
			t.Errorf("Deduplicate(%v) 返回 %d，原切片变为 %v，期望长度 %d 和前缀 %v",
				tc.nums, k, input, len(tc.want), tc.want)
		}
	}
}

func TestMinSubarrayLen(t *testing.T) {
	for _, tc := range []struct {
		nums   []int
		target int
		want   int
	}{
		{nil, 1, 0},
		{[]int{5}, 5, 1},
		{[]int{5}, 6, 0},
		{[]int{2, 3, 1, 2, 4, 3}, 7, 2},
		{[]int{2, 3, 1, 2, 4, 3}, 20, 0},
		{[]int{1, 1, 1, 1}, 4, 4},
		{[]int{1, 2, 10, 1}, 7, 1},
		{[]int{4, 3, 1, 1}, 6, 2},
		{[]int{2, 1, 2, 1, 2}, 5, 3},
	} {
		if got := MinSubarrayLen(tc.nums, tc.target); got != tc.want {
			t.Errorf("MinSubarrayLen(%v, %d) = %d, want %d", tc.nums, tc.target, got, tc.want)
		}
	}
}

func TestValidBrackets(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want bool
	}{
		{"", true},
		{"()[]{}", true},
		{"([]){}", true},
		{"{[()]}", true},
		{"([)]", false},
		{"(]", false},
		{"(", false},
		{"]", false},
		{"())", false},
		{"[[]", false},
	} {
		if got := ValidBrackets(tc.s); got != tc.want {
			t.Errorf("ValidBrackets(%q) = %t, want %t", tc.s, got, tc.want)
		}
	}
}
