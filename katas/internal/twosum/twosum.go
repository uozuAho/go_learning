package twosum

// given a list of ints and target, find _the_ pair of
// numbers that add to the target, and return their indices
func TwoSum(nums []int, target int) []int {
	return naiveTwoSum(nums, target)
}

func naiveTwoSum(nums []int, target int) []int {
	for i, x1 := range nums {
		for j, x2 := range nums[i+1:] {
			if x1+x2 == target {
				return []int{i, i + j + 1}
			}
		}
	}
	return []int{-1, -1}
}
