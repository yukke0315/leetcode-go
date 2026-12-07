package solution

// 347. Top K Frequent Elements (Medium)
// https://leetcode.com/problems/top-k-frequent-elements/
//
// 計算量: O(n) time / O(n) space
func topKFrequent(nums []int, k int) []int {
	cnt := make(map[int]int)

	for _, n := range nums {
		cnt[n]++
	}

	s := make([][]int, len(nums)+1)
	for n, v := range cnt {
		s[v] = append(s[v], n)
	}

	result := make([]int, 0, k)
	for i := len(nums); i >= 0; i-- {
		for _, n := range s[i] {
			result = append(result, n)
			k--
			if k == 0 {
				return result
			}
		}
	}
	return nil
}
