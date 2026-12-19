package solution

import (
	"slices"
	"testing"
	"time"
)

func TestTwoSum(t *testing.T) {
	const n = 30000

	// 長さ 3×10^4。-1000 が並び、答えは最後の 2 つ（500 + 500）
	bigRight := make([]int, n)
	for i := range n - 2 {
		bigRight[i] = -1000
	}
	bigRight[n-2], bigRight[n-1] = 500, 500

	// 長さ 3×10^4。間はすべて 500 で、答えは両端（1 + 1000）
	bigEnds := make([]int, n)
	for i := range bigEnds {
		bigEnds[i] = 500
	}
	bigEnds[0], bigEnds[n-1] = 1, 1000

	tests := []struct {
		name    string
		numbers []int
		target  int
		want    []int
	}{
		{"例1", []int{2, 7, 11, 15}, 9, []int{1, 2}},
		{"例2", []int{2, 3, 4}, 6, []int{1, 3}},
		{"例3", []int{-1, 0}, -1, []int{1, 2}},
		{"要素 2 つ", []int{1, 2}, 3, []int{1, 2}},
		{"同じ要素を 2 回使わない（3+3 ではない）", []int{1, 2, 3, 5}, 6, []int{1, 4}},
		{"同じ値の別の要素は使える", []int{1, 1, 3}, 2, []int{1, 2}},
		{"答えが両端", []int{1, 2, 3, 4, 10}, 11, []int{1, 5}},
		{"答えが真ん中", []int{1, 3, 4, 5, 9}, 9, []int{3, 4}},
		{"負数だけ", []int{-5, -3, -1, 0}, -8, []int{1, 2}},
		{"正負が混ざる", []int{-3, -1, 2, 5, 6}, 3, []int{1, 5}},
		{"target が 0 で同じ値どうし", []int{-2, 0, 0, 3}, 0, []int{2, 3}},
		{"3×10^4 個で答えが右端の 2 つ", bigRight, 1000, []int{n - 1, n}},
		{"3×10^4 個で答えが両端", bigEnds, 1001, []int{1, n}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := twoSum(tt.numbers, tt.target)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.numbers), d)
			}
			if !slices.Equal(got, tt.want) {
				if len(tt.numbers) > 20 {
					t.Errorf("twoSum(len=%d, %d) = %v, want %v", len(tt.numbers), tt.target, got, tt.want)
				} else {
					t.Errorf("twoSum(%v, %d) = %v, want %v", tt.numbers, tt.target, got, tt.want)
				}
			}
		})
	}
}
