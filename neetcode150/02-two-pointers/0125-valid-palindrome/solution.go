package solution

import "unicode"

// 125. Valid Palindrome (Easy)
// https://leetcode.com/problems/valid-palindrome/
//
// 計算量: O(n) time / O(n) space
func isPalindrome(s string) bool {
	var x []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			x = append(x, unicode.ToLower(r))
		}
	}

	for i := 0; i < len(x)/2; i++ {
		if x[i] != x[len(x)-i-1] {
			return false
		}
	}

	return true
}
