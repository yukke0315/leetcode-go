package solution

import "slices"

// 15. 3Sum (Medium)
// https://leetcode.com/problems/3sum/
//
// 計算量: O(n^2logn) time / O(1) space
func threeSum(nums []int) [][]int {
	slices.Sort(nums)  // 小さい順にして探索範囲を縮めやすく
	var result [][]int // 結果スライス

	for i := 0; i < len(nums); i++ {
		// 重複をはじく
		if i != 0 && nums[i] == nums[i-1] {
			continue
		}
		for j := i + 1; j < len(nums); j++ {
			if j != i+1 && nums[j] == nums[j-1] {
				continue
			}
			target := -(nums[i] + nums[j])

			lo := j + 1
			hi := len(nums) - 1

			for lo <= hi {
				k := lo + (hi-lo)/2 // 探索の真ん中

				if nums[k] > target {
					hi = k - 1
				} else if nums[k] == target {
					result = append(result, []int{nums[i], nums[j], nums[k]})
					break
				} else {
					lo = k + 1
				}
			}
		}
	}
	return result
}
