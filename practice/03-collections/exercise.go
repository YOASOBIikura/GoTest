package collections

func Unique(nums []int) []int {
	// TODO: 按首次出现的顺序去重。
	res := make([]int, 0)
	if len(nums) == 0 || nums == nil {
		return res
	}
	counts := make(map[int]bool)
	for _, num := range nums {
		if _, ok := counts[num]; ok {
			continue
		} else {
			res = append(res, num)
			counts[num] = true
		}
	}
	return res
}

func FirstUniqueRune(text string) (rune, bool) {
	// TODO: 找到第一个只出现一次的字符。
	if len(text) == 0 || text == "" {
		return 0, false
	}
	code := []rune(text)
	seen := make(map[rune]int)
	for _, c := range code {
		seen[c]++
	}
	for _, cs := range code {
		if seen[cs] == 1 {
			return cs, true
		}
	}
	return 0, false
}
