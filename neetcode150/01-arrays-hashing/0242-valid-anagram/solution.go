package solution

// 242. Valid Anagram (Easy)
// https://leetcode.com/problems/valid-anagram/
//
// 計算量: O(n) time / O(1) space
func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	cnt := make(map[rune]int, 26)

	for _, r := range s {
		cnt[r]++
	}

	for _, r := range t {
		cnt[r]--
	}

	for _, c := range cnt {
		if c != 0 {
			return false
		}
	}
	return true
}
