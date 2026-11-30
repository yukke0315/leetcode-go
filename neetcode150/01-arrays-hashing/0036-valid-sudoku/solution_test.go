package solution

import "testing"

// board は 9 行の文字列から [][]byte を作る。'.' は空マス。
func board(rows ...string) [][]byte {
	b := make([][]byte, len(rows))
	for i, r := range rows {
		b[i] = []byte(r)
	}
	return b
}

const empty = "........."

func TestIsValidSudoku(t *testing.T) {
	tests := []struct {
		name  string
		board [][]byte
		want  bool
	}{
		{"例1", board(
			"53..7....",
			"6..195...",
			".98....6.",
			"8...6...3",
			"4..8.3..1",
			"7...2...6",
			".6....28.",
			"...419..5",
			"....8..79",
		), true},
		{"例2", board(
			"83..7....",
			"6..195...",
			".98....6.",
			"8...6...3",
			"4..8.3..1",
			"7...2...6",
			".6....28.",
			"...419..5",
			"....8..79",
		), false},
		{"全部空", board(empty, empty, empty, empty, empty, empty, empty, empty, empty), true},
		{"全部埋まった正しい盤面", board(
			"534678912",
			"672195348",
			"198342567",
			"859761423",
			"426853791",
			"713924856",
			"961537284",
			"287419635",
			"345286179",
		), true},
		{"行だけで重複", board(
			"1...1....",
			empty, empty, empty, empty, empty, empty, empty, empty,
		), false},
		{"列だけで重複", board(
			"1........",
			empty, empty, empty,
			"1........",
			empty, empty, empty, empty,
		), false},
		{"左上の 3x3 だけで重複", board(
			"1........",
			".1.......",
			empty, empty, empty, empty, empty, empty, empty,
		), false},
		{"真ん中の 3x3 だけで重複", board(
			empty, empty, empty,
			"...5.....",
			empty,
			".....5...",
			empty, empty, empty,
		), false},
		{"右下の 3x3 だけで重複", board(
			empty, empty, empty, empty, empty, empty,
			"......9..",
			empty,
			"........9",
		), false},
		{"同じ数字が別の 3x3 に（行も列も違う）", board(
			"....7....",
			empty, empty, empty,
			".7.......",
			empty, empty, empty, empty,
		), true},
		{"3x3 の境目をまたいで斜めに隣接", board(
			empty, empty,
			"..4......",
			"...4.....",
			empty, empty, empty, empty, empty,
		), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidSudoku(tt.board); got != tt.want {
				t.Errorf("isValidSudoku() = %v, want %v", got, tt.want)
			}
		})
	}
}
