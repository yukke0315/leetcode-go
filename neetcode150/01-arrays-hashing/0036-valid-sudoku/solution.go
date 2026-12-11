package solution

// 36. Valid Sudoku (Medium)
// https://leetcode.com/problems/valid-sudoku/
//
// 計算量: O(1) time / O(1) space
func isValidSudoku(board [][]byte) bool {
	for i := 0; i < 9; i++ {
		seen := make([]bool, 10)
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				continue
			}
			n := board[i][j] - '0'

			if seen[n] {
				return false
			}
			seen[n] = true
		}
	}

	for j := 0; j < 9; j++ {
		seen := make([]bool, 10)
		for i := 0; i < 9; i++ {
			if board[i][j] == '.' {
				continue
			}
			n := board[i][j] - '0'

			if seen[n] {
				return false
			}
			seen[n] = true
		}
	}

	for i := 0; i < 9; i += 3 {
		for j := 0; j < 9; j += 3 {
			seen := make([]bool, 10)
			for a := 0; a < 3; a++ {
				for b := 0; b < 3; b++ {
					if board[i+a][j+b] == '.' {
						continue
					}
					n := board[i+a][j+b] - '0'
					if seen[n] {
						return false
					}
					seen[n] = true
				}
			}
		}
	}
	return true
}
