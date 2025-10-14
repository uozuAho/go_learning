package threesum

import (
	"fmt"
	"sort"
)

// On^3
func Naive(nums []int) [][]int {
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

// On^3, no expensive fmt.*
func NaiveNoFmt(nums []int) [][]int {
	triplets_set := make(map[[3]int]struct{})
	triplets := [][]int{}
	for i := 0; i < len(nums)-2; i++ {
		for j := i + 1; j < len(nums)-1; j++ {
			for k := j + 1; k < len(nums); k++ {
				vi, vj, vk := nums[i], nums[j], nums[k]
				if vi+vj+vk == 0 {
					triplet := []int{vi, vj, vk}
					sort.Ints(triplet)
					var triplet_arr [3]int
					copy(triplet_arr[:], triplet)
					if _, ok := triplets_set[triplet_arr]; !ok {
						triplets_set[triplet_arr] = struct{}{}
						triplets = append(triplets, triplet)
					}
				}
			}
		}
	}
	return triplets
}

// O(n^2 * logn)
// brute force first two, binary search for last number
func BinSearch(nums []int) [][]int {
	sort.Ints(nums)
	triplets_set := make(map[[3]int]struct{})
	triplets := [][]int{}
	for i := 0; i < len(nums)-2; i++ {
		for j := i + 1; j < len(nums)-1; j++ {
			vi, vj := nums[i], nums[j]
			want := -vi - vj
			if k := binFind(nums, want, j+1); k >= 0 {
				triplet := []int{vi, vj, want}
				var triplet_arr [3]int
				copy(triplet_arr[:], triplet)
				if _, ok := triplets_set[triplet_arr]; !ok {
					triplets_set[triplet_arr] = struct{}{}
					triplets = append(triplets, triplet)
				}
			}
		}
	}
	return triplets
}

// Return the idx of the first given num, else -1
// Uses binary search. Assumes nums are sorted.
func binFind(nums []int, num int, lo int) int {
	hi := len(nums) - 1
	for lo <= hi {
		mid := (lo + hi) / 2
		if nums[mid] == num {
			return mid
		}
		if nums[mid] < num {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return -1
}

// idea: keep count seen ints & pair sums
/*
 1     seen: (1: 1)
 2     seen: (1: 1, 2: 1)           sums (3: 1,2)
-1     seen: (-1: 1, 1: 1, 2: 1).   sums (3: (1,2) 0: (1,-1), 1: (2,-1))
*/

// idea2 (from other leetcode solution)
// -1   0    1     3    6      <-- sort input
//  i   j               k      <-- fix i, set j & k to opposite ends
//  i   j          k           <-- while sum > 0, k-- (opposite for j)
//
// do for all i in range(nums)
// to prevent dupes, incr/decr j/k while they see the same value
// maybe speedup: binsearch j & k
