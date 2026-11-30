package solution

// 36. Valid Sudoku (Medium)
// https://leetcode.com/problems/valid-sudoku/
//
// 計算量: O(?) time / O(?) space
func isValidSudoku(board [][]byte) bool {
	for i := 0; i < 9; i++ {
		cnt := make([]bool, 10)

		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				continue
			}

			n := board[i][j] - '0'
			if cnt[n] {
				return false
			}

			cnt[n] = true
		}
	}

	for j := 0; j < 9; j++ {
		cnt := make([]bool, 10)

		for i := 0; i < 9; i++ {
			if board[i][j] == '.' {
				continue
			}

			n := board[i][j] - '0'
			if cnt[n] {
				return false
			}

			cnt[n] = true
		}
	}

	for i := 0; i < 9; i += 3 {
		for j := 0; j < 9; j += 3 {
			cnt := make([]bool, 10)

			for a := 0; a < 3; a++ {
				for b := 0; b < 3; b++ {
					if board[i+a][j+b] == '.' {
						continue
					}

					n := board[i+a][j+b] - '0'
					if cnt[n] {
						return false
					}

					cnt[n] = true
				}
			}
		}
	}
	return true
}
