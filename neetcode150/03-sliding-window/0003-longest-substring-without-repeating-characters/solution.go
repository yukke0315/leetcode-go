package solution

// 3. Longest Substring Without Repeating Characters (Medium)
// https://leetcode.com/problems/longest-substring-without-repeating-characters/
//
// 計算量: O(n) time / O(n) space
func lengthOfLongestSubstring(s string) int {
	result := 0
	left := 0
	seen := make(map[rune]bool)
	chars := []rune(s)

	for right, r := range chars {
		for seen[r] {
			delete(seen, chars[left])
			left++
		}
		seen[r] = true
		result = max(result, right-left+1)
	}
	return result
}
