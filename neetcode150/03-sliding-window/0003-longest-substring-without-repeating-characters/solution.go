package solution

// 3. Longest Substring Without Repeating Characters (Medium)
// https://leetcode.com/problems/longest-substring-without-repeating-characters/
//
// 計算量: O(n) time / O(1) space
func lengthOfLongestSubstring(s string) int {
	seen := make(map[rune]bool)
	left := 0
	result := 0

	for right, r := range s {
		for seen[r] {
			seen[rune(s[left])] = false
			left++
		}
		result = max(result, right-left+1)
		seen[r] = true
	}
	return result
}
