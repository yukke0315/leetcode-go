package solution

// 128. Longest Consecutive Sequence (Medium)
// https://leetcode.com/problems/longest-consecutive-sequence/
//
// 計算量: O(n) time / O(n) space
func longestConsecutive(nums []int) int {
	seen := make(map[int]bool)
	for _, n := range nums {
		seen[n] = true
	}

	best := 0
	for n := range seen {
		if seen[n-1] {
			continue
		}

		x := n + 1
		length := 1
		for seen[x] {
			length++
			x++
		}

		best = max(best, length)
	}
	return best
}
