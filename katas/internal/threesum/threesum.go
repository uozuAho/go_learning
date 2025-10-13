package threesum

import (
	"fmt"
	"sort"
)

// On^3
func naive(nums []int) [][]int {
	triplets_set := make(map[string]struct{})
	triplets := [][]int{}
	for i := 0; i < len(nums)-2; i++ {
		for j := i + 1; j < len(nums)-1; j++ {
			for k := j + 1; k < len(nums); k++ {
				vi, vj, vk := nums[i], nums[j], nums[k]
				if vi+vj+vk == 0 {
					triplet := []int{vi, vj, vk}
					sort.Ints(triplet)
					triplet_str := fmt.Sprintf("%v", triplet)
					if _, ok := triplets_set[triplet_str]; !ok {
						triplets_set[triplet_str] = struct{}{}
						triplets = append(triplets, triplet)
					}
				}
			}
		}
	}
	return triplets
}
