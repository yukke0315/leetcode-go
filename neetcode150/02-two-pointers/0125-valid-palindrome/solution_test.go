package solution

import (
	"strings"
	"testing"
	"time"
)

func TestIsPalindrome(t *testing.T) {
	// 長さ 2×10^5。英数字と記号が混ざった回文
	half := strings.Repeat("Ab1, ", 20000) // 10^5 文字
	b := []byte(half)
	for i := len(half) - 1; i >= 0; i-- {
		b = append(b, half[i])
	}
	bigTrue := string(b)

	// 長さ 2×10^5。真ん中の 2 文字だけが違う
	side := strings.Repeat("a", 99999)
	bigFalse := side + "bc" + side

	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"例1", "A man, a plan, a canal: Panama", true},
		{"例2", "race a car", false},
		{"例3 空白だけ", " ", true},
		{"1 文字", "a", true},
		{"2 文字で違う", "ab", false},
		{"大文字と小文字は同じ扱い", "aA", true},
		{"数字と英字は別物", "0P", false},
		{"数字だけの回文", "12321", true},
		{"数字だけで回文でない", "123", false},
		{"記号だけ", ".,;!", true},
		{"記号が片側だけにある", "a.", true},
		{"記号が真ん中にある", "ab_a", true},
		{"記号が続いて偏っている", "ab...,,,BA", true},
		{"英字のすぐ外側の記号 @ [ ` {", "@A[b`B{a", true},
		{"数字のすぐ外側の記号 / :", "/1x1:", true},
		{"最後の 1 組だけ違う", "abcdba", false},
		{"2×10^5 文字の回文", bigTrue, true},
		{"2×10^5 文字で真ん中だけ違う", bigFalse, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := isPalindrome(tt.s)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.s), d)
			}
			if got != tt.want {
				if len(tt.s) > 40 {
					t.Errorf("isPalindrome(len=%d) = %v, want %v", len(tt.s), got, tt.want)
				} else {
					t.Errorf("isPalindrome(%q) = %v, want %v", tt.s, got, tt.want)
				}
			}
		})
	}
}
