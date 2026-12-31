package main

import "strings"

func CountWords(text string) interface{} {
	words := strings.Fields(text)
	counts := make(map[string]int)
	if len(words) == 0 {
		return counts
	}
	for _, word := range words {
		counts[strings.ToLower(word)]++
	}
	return counts
}

func TwoSum(nums []int, target int) (int, int) {
	seen := make(map[int]int)
	for x, num := range nums {
		temp_num := target - num
		if y, ok := seen[temp_num]; ok {
			return y, x
		}
		seen[num] = x
	}
	return -1, -1
}
