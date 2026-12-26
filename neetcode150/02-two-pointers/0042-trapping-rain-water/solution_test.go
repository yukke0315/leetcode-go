package solution

import (
	"testing"
	"time"
)

func TestTrap(t *testing.T) {
	const n = 20000

	// 長さ 2×10^4。両端だけ 10^5 で、間はすべて 0
	basin := make([]int, n)
	basin[0], basin[n-1] = 100000, 100000

	// 長さ 2×10^4。0, 1, 2, … と高くなり続ける
	slope := make([]int, n)
	for i := range slope {
		slope[i] = i
	}

	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{"例1", []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{"例2", []int{4, 2, 0, 3, 2, 5}, 9},
		{"1 本だけ", []int{5}, 0},
		{"2 本だけ", []int{3, 4}, 0},
		{"すべて 0", []int{0, 0, 0}, 0},
		{"すべて同じ高さ", []int{3, 3, 3, 3}, 0},
		{"だんだん高くなる", []int{1, 2, 3, 4}, 0},
		{"だんだん低くなる", []int{4, 3, 2, 1}, 0},
		{"山が 1 つ", []int{1, 3, 5, 2, 1}, 0},
		{"谷が 1 つ", []int{5, 1, 5}, 4},
		{"左右の高さが違う谷", []int{2, 0, 7}, 2},
		{"左右の高さが違う谷（逆向き）", []int{7, 0, 2}, 2},
		{"谷の中に低い山がある", []int{6, 1, 3, 0, 6}, 14},
		{"谷が 2 つ", []int{3, 0, 5, 1, 4}, 6},
		{"両端が 0", []int{0, 4, 1, 4, 0}, 3},
		{"2×10^4 本で両端だけ高い", basin, 100000 * (n - 2)},
		{"2×10^4 本で高くなり続ける", slope, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := trap(tt.height)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.height), d)
			}
			if got != tt.want {
				if len(tt.height) > 20 {
					t.Errorf("trap(len=%d) = %d, want %d", len(tt.height), got, tt.want)
				} else {
					t.Errorf("trap(%v) = %d, want %d", tt.height, got, tt.want)
				}
			}
		})
	}
}
