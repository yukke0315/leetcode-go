package solution

// 167. Two Sum II - Input Array Is Sorted (Medium)
// https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/
//
// 計算量: O(n log n) time / O(1) space
func twoSum(numbers []int, target int) []int {
	for i := 0; i < len(numbers); i++ {
		lo := i + 1
		hi := len(numbers) - 1
		gap := target - numbers[i]

		for lo <= hi {
			j := (lo + hi) / 2

			if numbers[j] < gap {
				lo = j + 1
			} else if numbers[j] > gap {
				hi = j - 1
			} else {
				return []int{i + 1, j + 1}
			}
		}
	}
	return nil
}
