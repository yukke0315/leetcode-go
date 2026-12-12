package solution

import "unicode"

// 125. Valid Palindrome (Easy)
// https://leetcode.com/problems/valid-palindrome/
//
// 計算量: O(n) time / O(n) space
func isPalindrome(s string) bool {
	var ad []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			ad = append(ad, unicode.ToLower(r))
		}
	}

	for i := 0; i < len(ad)/2; i++ {
		if ad[i] != ad[len(ad)-i-1] {
			return false
		}
	}
	return true
}
