package solution

// 11. Container With Most Water (Medium)
// https://leetcode.com/problems/container-with-most-water/
//
// 計算量: O(n) time / O(1) space
func maxArea(height []int) int {
	area := 0 // 最大容量用
	w := 0    // 容量一時保存用

	left := 0
	right := len(height) - 1

	for left < right {
		h := min(height[left], height[right]) // 低いほうを高さとする
		w = h * (right - left)                // 今回の容量
		area = max(area, w)                   // 最大容量の更新

		// 低いほうをずらす
		if height[left] < height[right] {
			left++
		} else if height[left] > height[right] {
			right--
		} else {
			left++
			right--
		}
	}
	return area
}
