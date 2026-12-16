package solution

import (
	"strconv"
	"strings"
)

// 271. Encode And Decode Strings (Medium)
// https://leetcode.com/problems/encode-and-decode-strings/
//
// 計算量: Encode O(n+N) time / O(n+N) space, Decode O(n) time / O(n) space
// （n = 要素数, N = 全要素の文字数の合計。Go の文字列の切り出しはコピーしないので Decode に N が出ない）
type Codec struct{}

// Encodes a list of strings to a single string.
func (codec *Codec) Encode(strs []string) string {
	var encoded strings.Builder
	for _, s := range strs {
		encoded.WriteString(strconv.Itoa(len(s)))
		encoded.WriteString("#")
		encoded.WriteString(s)
	}
	return encoded.String()
}

// Decodes a single string to a list of strings.
func (codec *Codec) Decode(strs string) []string {
	decoded := []string{}
	i := 0
	for i < len(strs) {
		j := i
		for strs[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(strs[i:j])
		end := j + length + 1
		decoded = append(decoded, strs[j+1:end])
		i = end
	}
	return decoded
}
