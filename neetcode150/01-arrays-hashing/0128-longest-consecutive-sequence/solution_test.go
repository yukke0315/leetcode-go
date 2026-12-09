package solution

import (
	"testing"
	"time"
)

func TestLongestConsecutive(t *testing.T) {
	big := make([]int, 100000)
	for i := range big {
		big[i] = len(big) - i // 100000, 99999, ..., 1
	}

	// 1 が 50000 個、そのあとに 2, 3, ..., 50001
	dup := make([]int, 0, 100000)
	for range 50000 {
		dup = append(dup, 1)
	}
	for v := 2; len(dup) < cap(dup); v++ {
		dup = append(dup, v)
	}

	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"例1", []int{100, 4, 200, 1, 3, 2}, 4},
		{"例2", []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}, 9},
		{"例3", []int{1, 0, 1, 2}, 3},
		{"空", []int{}, 0},
		{"1 要素", []int{5}, 1},
		{"全部同じ値", []int{7, 7, 7}, 1},
		{"どれもつながらない", []int{1, 3, 5, 7}, 1},
		{"負の数を含む", []int{-1, -3, -2, 0}, 4},
		{"並びが長い方を選ぶ", []int{10, 5, 12, 3, 55, 30, 4, 11, 2}, 4},
		{"同じ長さの並びが 2 つ", []int{1, 2, 3, 10, 11, 12}, 3},
		{"重複と負の数が混ざる", []int{9, 1, 4, 7, 3, -1, 0, 5, 8, -1, 6}, 7},
		{"制約の両端", []int{-1000000000, 1000000000}, 1},
		{"10^5 要素", big, 100000},
		{"同じ値が 5×10^4 個 + 長い並び", dup, 50001},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			got := longestConsecutive(tt.nums)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.nums), d)
			}
			if got != tt.want {
				if len(tt.nums) > 20 {
					t.Errorf("longestConsecutive(len=%d) = %d, want %d", len(tt.nums), got, tt.want)
				} else {
					t.Errorf("longestConsecutive(%v) = %d, want %d", tt.nums, got, tt.want)
				}
			}
		})
	}
}
