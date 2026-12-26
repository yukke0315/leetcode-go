package solution

// 11. Container With Most Water (Medium)
// https://leetcode.com/problems/container-with-most-water/
//
// 計算量: O(n) time / O(1) space
func maxArea(height []int) int {
	left := 0
	right := len(height) - 1
	result := 0

	for left < right {
		h := min(height[left], height[right])
		area := h * (right - left)
		result = max(result, area)

		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}
	return result
}
