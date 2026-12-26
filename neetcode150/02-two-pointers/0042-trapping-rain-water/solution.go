package solution

// 42. Trapping Rain Water (Hard)
// https://leetcode.com/problems/trapping-rain-water/
//
// 計算量: O(n) time / O(1) space
func trap(height []int) int {
	left := 0
	right := len(height) - 1
	result := 0
	hi := 0

	for left < right {
		h := min(height[left], height[right])
		if h > hi {
			result += (h - hi) * (right - left - 1)
			hi = h
		}

		if height[left] < height[right] {
			left++
			if left < right {
				result -= min(height[left], hi)
			}
		} else if height[left] == height[right] {
			left++
			right--
			if left < right {
				result -= min(height[left], hi)
				result -= min(height[right], hi)
			} else if left == right {
				result -= min(height[left], hi)
			}
		} else {
			right--
			if left < right {
				result -= min(height[right], hi)
			}
		}
	}
	return result
}
