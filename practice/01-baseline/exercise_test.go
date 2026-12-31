package baseline

import (
	"maps"
	"testing"
)

func TestCountWords(t *testing.T) {
	for _, tc := range []struct {
		text string
		want map[string]int
	}{
		{"", map[string]int{}},
		{"  \t\n", map[string]int{}},
		{"Go  go\tGO\n后端 后端", map[string]int{"go": 3, "后端": 2}},
		{"Go,\u3000go", map[string]int{"go,": 1, "go": 1}},
	} {
		got := CountWords(tc.text)
		if got == nil || !maps.Equal(got, tc.want) {
			t.Errorf("CountWords(%q) = %v, want %v (non-nil)", tc.text, got, tc.want)
		}
	}
}

func TestTwoSum(t *testing.T) {
	for _, tc := range []struct {
		nums   []int
		target int
		i, j   int
	}{
		{[]int{3, 3, 8}, 6, 0, 1},
		{[]int{9, -4, 6, 7}, 3, 1, 3},
		{[]int{0, 5, 0}, 0, 0, 2},
		{[]int{3}, 6, -1, -1},
		{[]int{1, 2, 3}, 9, -1, -1},
		{nil, 0, -1, -1},
	} {
		i, j := TwoSum(tc.nums, tc.target)
		if i != tc.i || j != tc.j {
			t.Errorf("TwoSum(%v, %d) = (%d, %d), want (%d, %d)", tc.nums, tc.target, i, j, tc.i, tc.j)
		}
	}
}
