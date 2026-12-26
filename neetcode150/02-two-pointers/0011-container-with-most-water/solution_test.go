package solution

import (
	"testing"
	"time"
)

func TestMaxArea(t *testing.T) {
	const n = 100000

	// 長さ 10^5。すべて 10^4
	flat := make([]int, n)
	for i := range flat {
		flat[i] = 10000
	}

	// 長さ 10^5。真ん中の隣り合う 2 本だけ 10^4 で、残りは 0
	middle := make([]int, n)
	middle[n/2], middle[n/2+1] = 10000, 10000

	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{"例1", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{"例2", []int{1, 1}, 1},
		{"線 2 本で高さが違う", []int{3, 9}, 3},
		{"すべて 0", []int{0, 0, 0}, 0},
		{"片方が 0", []int{0, 5}, 0},
		{"だんだん高くなる", []int{1, 2, 3, 4, 5}, 6},
		{"だんだん低くなる", []int{5, 4, 3, 2, 1}, 6},
		{"すべて同じ高さ", []int{4, 4, 4, 4}, 12},
		{"高い 2 本が隣り合う", []int{1, 2, 100, 90, 2, 1}, 90},
		{"高い 2 本が離れている", []int{1, 9, 1, 1, 9, 1}, 27},
		{"間に高い線があっても関係ない", []int{5, 1, 20, 1, 5}, 20},
		{"10^5 本すべて同じ高さ", flat, 10000 * (n - 1)},
		{"10^5 本で高いのは真ん中の 2 本だけ", middle, 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := maxArea(tt.height)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.height), d)
			}
			if got != tt.want {
				if len(tt.height) > 20 {
					t.Errorf("maxArea(len=%d) = %d, want %d", len(tt.height), got, tt.want)
				} else {
					t.Errorf("maxArea(%v) = %d, want %d", tt.height, got, tt.want)
				}
			}
		})
	}
}
