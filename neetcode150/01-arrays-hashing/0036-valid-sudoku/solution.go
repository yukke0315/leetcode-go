package solution

// 36. Valid Sudoku (Medium)
// https://leetcode.com/problems/valid-sudoku/
//
// 計算量: O(1) time / O(1) space
func isValidSudoku(board [][]byte) bool {
	// 行を見る
	for i := 0; i < 9; i++ {
		var seen [10]bool // 見た数字(各行ごとに新しく)
		// 行のどの位置か
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				continue
			}
			x := board[i][j] - '0'
			if seen[x] {
				return false
			}
			seen[x] = true
		}
	}
	// 列を見る
	for j := 0; j < 9; j++ {
		var seen [10]bool // 見た数字(各列ごとに新しく)
		// 列のどの位置か
		for i := 0; i < 9; i++ {
			if board[i][j] == '.' {
				continue
			}
			x := board[i][j] - '0'
			if seen[x] {
				return false
			}
			seen[x] = true
		}
	}
	// 3*3ブロックを見る
	for i := 0; i < 9; i += 3 {
		for j := 0; j < 9; j += 3 {
			var seen [10]bool // 見た数字(各ブロックごとに新しく)
			for a := 0; a < 3; a++ {
				for b := 0; b < 3; b++ {
					if board[i+a][j+b] == '.' {
						continue
					}
					x := board[i+a][j+b] - '0'
					if seen[x] {
						return false
					}
					seen[x] = true
				}
			}
		}
	}
	return true
}
