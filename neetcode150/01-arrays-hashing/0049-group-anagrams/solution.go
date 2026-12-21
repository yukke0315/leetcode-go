package solution

// 49. Group Anagrams (Medium)
// https://leetcode.com/problems/group-anagrams/
//
// 計算量: O(n*klogk) time / O(n*k) space
import "slices"

func groupAnagrams(strs []string) [][]string {
	alp := make(map[string][]string)

	for _, s := range strs {
		b := []byte(s)
		slices.Sort(b)
		key := string(b)
		alp[key] = append(alp[key], s)
	}

	result := make([][]string, 0, len(alp))

	for _, g := range alp {
		result = append(result, g)
	}
	return result
}
