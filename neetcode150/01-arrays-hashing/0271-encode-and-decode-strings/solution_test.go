package solution

import (
	"slices"
	"strings"
	"testing"
)

// Encode したものを Decode して、元のリストに戻るかを見る。
func TestCodec(t *testing.T) {
	many := make([]string, 200)
	for i := range many {
		many[i] = strings.Repeat("x", i%7)
	}

	tests := []struct {
		name string
		strs []string
	}{
		{"例1", []string{"Hello", "World"}},
		{"例2", []string{""}},
		{"1 要素", []string{"abc"}},
		{"空文字だけ複数", []string{"", "", ""}},
		{"空文字が間に混ざる", []string{"a", "", "b", ""}},
		{"# を含む", []string{"#", "a#b", "##"}},
		{"記号いろいろ", []string{",", ";", "|", "/", "\\"}},
		{"数字だけ", []string{"123", "45", "0"}},
		{"数字と # の組み合わせ", []string{"4#abc", "1#", "#3"}},
		{"空白・改行・タブ", []string{"a b", "\n", "\t", " "}},
		{"10 文字以上", []string{"abcdefghijkl", "x"}},
		{"200 文字", []string{strings.Repeat("a", 200), "b"}},
		{"0 番と 255 番の文字", []string{"\x00", "\xff", "a\x00b"}},
		{"200 要素", many},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Codec
			enc := c.Encode(tt.strs)
			got := c.Decode(enc)
			if !slices.Equal(got, tt.strs) {
				t.Errorf("Decode(Encode(%q)) = %q, encoded = %q", tt.strs, got, enc)
			}
		})
	}
}
