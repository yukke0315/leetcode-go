package solution

// 347. Top K Frequent Elements (Medium)
// https://leetcode.com/problems/top-k-frequent-elements/
//
// 計算量: O(n) time / O(n) space
func topKFrequent(nums []int, k int) []int {
	cnt := make(map[int]int) // 各数字の回数カウント

	for _, n := range nums {
		cnt[n]++
	}
	x := make([][]int, len(nums)+1)
	for n, c := range cnt {
		x[c] = append(x[c], n) // cntのきーばりゅを逆にする
	}
	result := make([]int, 0, k) // 返り値用
	for i := len(nums); i > 0; i-- {
		for _, n := range x[i] {
			result = append(result, n)
			k--
			if k == 0 {
				return result
			}
		}
	}
	return nil
}
