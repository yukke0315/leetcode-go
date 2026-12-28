package solution

import (
	"strings"
	"testing"
	"time"
)

func TestLengthOfLongestSubstring(t *testing.T) {
	// 空白から ~ までの 95 種類の文字を 1 つずつ並べたもの
	var b strings.Builder
	for c := byte(' '); c <= '~'; c++ {
		b.WriteByte(c)
	}
	all := b.String()

	tests := []struct {
		name string
		s    string
		want int
	}{
		{"例1", "abcabcbb", 3},
		{"例2", "bbbbb", 1},
		{"例3", "pwwkew", 3},
		{"空文字列", "", 0},
		{"1 文字だけ", "a", 1},
		{"空白 1 つ", " ", 1},
		{"重複なし", "abcdef", 6},
		{"最初と最後が同じ", "abca", 3},
		{"真ん中で同じ文字が続く", "abba", 2},
		{"少し戻った文字と重複する", "dvdf", 3},
		{"離れた文字と重複する", "tmmzuxt", 5},
		{"最長が最後にある", "aabcd", 4},
		{"記号と数字と空白", "a1 !a1", 4},
		{"大文字と小文字は別の文字", "aAbB", 4},
		{"95 種類すべて", all, 95},
		{"5×10^4 文字で同じ文字だけ", strings.Repeat("a", 50000), 1},
		{"5×10^4 文字で 95 種類のくり返し", strings.Repeat(all, 527)[:50000], 95},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := lengthOfLongestSubstring(tt.s)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.s), d)
			}
			if got != tt.want {
				if len(tt.s) > 100 {
					t.Errorf("lengthOfLongestSubstring(len=%d) = %d, want %d", len(tt.s), got, tt.want)
				} else {
					t.Errorf("lengthOfLongestSubstring(%q) = %d, want %d", tt.s, got, tt.want)
				}
			}
		})
	}
}
