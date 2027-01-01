package algorithms

func FirstIndex(nums []int, target int) int {
	// TODO: 返回目标值第一次出现的下标。
	left, right := 0, len(nums)-1
	for left <= right {
		mid := left + (right-left)/2
		if nums[mid] == target {
			left_mid := FirstIndex(nums[:mid], target)
			if left_mid != -1 {
				return left_mid
			}
			return mid
		} else if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

func Deduplicate(nums []int) int {
	// TODO: 原地去重，返回不同整数的个数。
	res := 0
	if nums == nil || len(nums) == 0 {
		return res
	}
	i, j := 0, 0
	res++
	for j <= len(nums)-1 {
		if nums[i] != nums[j] {
			res++
			i++
			nums[i] = nums[j]
		}
		j++
	}
	return res
}

func MinSubarrayLen(nums []int, target int) int {
	// TODO: 返回满足目标和的最短连续子数组长度。
	if nums == nil || len(nums) == 0 {
		return 0
	}
	i, j := 0, 0
	res := 0
	sum := 0
	for j < len(nums) {
		sum += nums[j]
		for i <= j && sum >= target {
			length := j - i + 1
			if res == 0 || length < res {
				res = length
			}
			sum -= nums[i]
			i++
		}
		j++
	}

	return res
}

func ValidBrackets(s string) bool {
	// TODO: 检查括号是否正确配对和嵌套。
	if s == "" || len(s) == 0 {
		return true
	}
	list := []byte(s)
	stake := []byte{}
	res := true
	for i := 0; i < len(list); i++ {
		if list[i] == '(' || list[i] == '[' || list[i] == '{' {
			stake = append(stake, list[i])
		} else {
			if len(stake) == 0 {
				res = false
				break
			}
			last := stake[len(stake)-1]
			if (last == '(' && list[i] == ')') || (last == '[' && list[i] == ']') || (last == '{' && list[i] == '}') {
				stake = stake[:len(stake)-1]
			} else {
				res = false
				break
			}
		}

	}
	if len(stake) != 0 {
		return false
	}
	return res
}
