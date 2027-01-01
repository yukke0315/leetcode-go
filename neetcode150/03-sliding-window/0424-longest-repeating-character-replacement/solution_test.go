package solution

import (
	"strings"
	"testing"
	"time"
)

func TestCharacterReplacement(t *testing.T) {
	tests := []struct {
		name string
		s    string
		k    int
		want int
	}{
		{"例1", "ABAB", 2, 4},
		{"例2", "AABABBA", 1, 4},
		{"1 文字だけ", "A", 0, 1},
		{"全部同じ", "AAAA", 2, 4},
		{"k=0 で全部違う", "ABCDE", 0, 1},
		{"k=0 で同じ文字が続く", "AABBB", 0, 3},
		{"全部違う", "ABCDE", 1, 2},
		{"k が余る", "ABBB", 2, 4},
		{"k が文字列の長さと同じ", "ABC", 3, 3},
		{"先頭の 1 文字だけ違う", "BAAA", 1, 4},
		{"末尾の 1 文字だけ違う", "AAAB", 1, 4},
		{"離れた同じ文字をつなぐ", "ABCA", 2, 4},
		{"途中がいちばん長い", "AAABBBBCAA", 1, 5},
		{"10^5 文字で全部同じ", strings.Repeat("A", 100000), 0, 100000},
		{"10^5 文字で AB の繰り返し", strings.Repeat("AB", 50000), 100, 201},
		{"10^5 文字で前半 A 後半 B", strings.Repeat("A", 50000) + strings.Repeat("B", 50000), 1000, 51000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := characterReplacement(tt.s, tt.k)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.s), d)
			}
			if got != tt.want {
				if len(tt.s) > 20 {
					t.Errorf("characterReplacement(len=%d, %d) = %d, want %d", len(tt.s), tt.k, got, tt.want)
				} else {
					t.Errorf("characterReplacement(%q, %d) = %d, want %d", tt.s, tt.k, got, tt.want)
				}
			}
		})
	}
}
