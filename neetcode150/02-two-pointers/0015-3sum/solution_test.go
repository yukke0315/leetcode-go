package solution

import (
	"slices"
	"testing"
	"time"
)

// normalize は、3 つ組の中と 3 つ組どうしの順番をそろえたコピーを返す。
// 答えの順番は問わないので、比べる前に両方に通す。
func normalize(ts [][]int) [][]int {
	out := make([][]int, 0, len(ts))
	for _, t := range ts {
		c := slices.Clone(t)
		slices.Sort(c)
		out = append(out, c)
	}
	slices.SortFunc(out, slices.Compare[[]int])
	return out
}

func TestThreeSum(t *testing.T) {
	const n = 3000

	// 長さ 3000。すべて 0
	zeros := make([]int, n)

	// 長さ 3000。-2999 から 2999 までの奇数。奇数 3 つの和は奇数なので答えはない
	odds := make([]int, n)
	for i := range odds {
		odds[i] = 2*i - (n - 1)
	}

	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"例1", []int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{"例2", []int{0, 1, 1}, nil},
		{"例3", []int{0, 0, 0}, [][]int{{0, 0, 0}}},
		{"0 が 4 つでも答えは 1 組", []int{0, 0, 0, 0}, [][]int{{0, 0, 0}}},
		{"0 が 2 つだけ", []int{0, 0, 5}, nil},
		{"正の数だけ", []int{1, 2, 3, 4}, nil},
		{"負の数だけ", []int{-4, -3, -2, -1}, nil},
		{"同じ要素を 2 回使わない", []int{-4, 2, 1}, nil},
		{"同じ値の別の要素は使える", []int{-4, 2, 2}, [][]int{{-4, 2, 2}}},
		{"同じ負の値を 2 つ使う", []int{4, -2, -2}, [][]int{{-2, -2, 4}}},
		{"同じ値が多くても重複しない", []int{-2, 0, 0, 2, 2, -2}, [][]int{{-2, 0, 2}}},
		{"1 つの値から複数の組", []int{-5, 1, 4, 2, 3, 0, 5}, [][]int{{-5, 0, 5}, {-5, 1, 4}, {-5, 2, 3}}},
		{"端の値", []int{100000, -100000, 0}, [][]int{{-100000, 0, 100000}}},
		{"3000 個すべて 0", zeros, [][]int{{0, 0, 0}}},
		{"3000 個で答えなし", odds, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := slices.Clone(tt.nums) // 渡した先で並びが変わってもよいようにコピーを渡す
			start := time.Now()
			got := threeSum(in)
			if d := time.Since(start); d > time.Second {
				t.Errorf("len=%d で %v かかった（1 秒以内が目安）", len(tt.nums), d)
			}
			if !slices.EqualFunc(normalize(got), normalize(tt.want), slices.Equal[[]int]) {
				if len(tt.nums) > 20 || len(got) > 20 {
					t.Errorf("threeSum(len=%d) は %d 組を返した, want %d 組", len(tt.nums), len(got), len(tt.want))
				} else {
					t.Errorf("threeSum(%v) = %v, want %v", tt.nums, got, tt.want)
				}
			}
		})
	}
}
