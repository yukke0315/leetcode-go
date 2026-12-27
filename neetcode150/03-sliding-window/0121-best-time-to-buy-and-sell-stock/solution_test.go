package solution

import (
	"testing"
	"time"
)

func TestMaxProfit(t *testing.T) {
	const n = 100000

	// 長さ 10^5。10000 から 1 まで下がっていく（同じ値が 10 日ずつ続く）
	down := make([]int, n)
	// 長さ 10^5。0 から 9999 まで上がっていく（同じ値が 10 日ずつ続く）
	up := make([]int, n)
	for i := range n {
		down[i] = 10000 - i/10
		up[i] = i / 10
	}

	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{"例1", []int{7, 1, 5, 3, 6, 4}, 5},
		{"例2", []int{7, 6, 4, 3, 1}, 0},
		{"1 日だけ", []int{5}, 0},
		{"2 日で上がる", []int{1, 2}, 1},
		{"2 日で下がる", []int{2, 1}, 0},
		{"ずっと同じ", []int{3, 3, 3}, 0},
		{"最安値が最後の日", []int{2, 4, 1}, 2},
		{"最高値が最初の日", []int{9, 2, 6, 3}, 4},
		{"最安値のあとは少ししか上がらない", []int{3, 8, 1, 4}, 5},
		{"最安値のあとのほうが大きく上がる", []int{3, 5, 1, 7}, 6},
		{"0 円の日がある", []int{4, 0, 3}, 3},
		{"10^5 日で下がり続ける", down, 0},
		{"10^5 日で上がり続ける", up, 9999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := maxProfit(tt.prices)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.prices), d)
			}
			if got != tt.want {
				if len(tt.prices) > 20 {
					t.Errorf("maxProfit(len=%d) = %d, want %d", len(tt.prices), got, tt.want)
				} else {
					t.Errorf("maxProfit(%v) = %d, want %d", tt.prices, got, tt.want)
				}
			}
		})
	}
}
