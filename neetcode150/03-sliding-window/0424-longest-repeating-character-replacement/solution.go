package solution

// 424. Longest Repeating Character Replacement (Medium)
// https://leetcode.com/problems/longest-repeating-character-replacement/
//
// 計算量: O(n) time / O(1) space
func characterReplacement(s string, k int) int {
	result := 0
	i := 0
	x := 0                     // 最多
	seen := make(map[rune]int) // 見た文字の回数記録
	for j := 0; j < len(s); j++ {
		length := j - i + 1
		seen[rune(s[j])]++ // 回数記録
		x = max(x, seen[rune(s[j])])
		for length-x > k {
			seen[rune(s[i])]--
			i++
			length--
		}
		result = max(result, length)
	}
	return result
}
