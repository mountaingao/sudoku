package core

import (
	"math/rand"
	"time"
)

// Sudoku 数独游戏的核心数据结构
type Sudoku struct {
	Board      [9][9]int    // 数独棋盘，0表示空格
	Solution   [9][9]int    // 解决方案
	Difficulty string       // 难度级别
	GivenCells map[int]bool // 标记哪些单元格是初始给定的
}

// 难度级别常量
const (
	Easy   = "easy"
	Medium = "medium"
	Hard   = "hard"
	Expert = "expert"
)

// NewSudoku 创建一个新的数独游戏实例
func NewSudoku(difficulty string) *Sudoku {
	s := &Sudoku{
		Difficulty: difficulty,
		GivenCells: make(map[int]bool),
	}
	s.generateSolution()
	s.generatePuzzle()
	return s
}

// generateSolution 使用回溯算法生成一个完整的数独解决方案
func (s *Sudoku) generateSolution() {
	// 初始化随机数生成器
	rand.Seed(time.Now().UnixNano())

	// 填充对角线上的3x3子网格
	for i := 0; i < 9; i += 3 {
		s.fillBox(i, i)
	}

	// 使用回溯算法填充剩余的单元格
	s.solve()

	// 保存解决方案
	copy(s.Solution[:], s.Board[:])
}

// fillBox 填充指定位置的3x3子网格
func (s *Sudoku) fillBox(row, col int) {
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	rand.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})

	idx := 0
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			s.Board[row+i][col+j] = numbers[idx]
			idx++
		}
	}
}

// solve 使用回溯算法解决数独
func (s *Sudoku) solve() bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if s.Board[row][col] == 0 {
				// 随机排列数字1-9以增加变化性
				numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
				rand.Shuffle(len(numbers), func(i, j int) {
					numbers[i], numbers[j] = numbers[j], numbers[i]
				})

				for _, num := range numbers {
					if s.isValid(row, col, num) {
						s.Board[row][col] = num

						if s.solve() {
							return true
						}

						s.Board[row][col] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

// isValid 检查在指定位置放置数字是否有效
func (s *Sudoku) isValid(row, col, num int) bool {
	// 检查行
	for j := 0; j < 9; j++ {
		if s.Board[row][j] == num {
			return false
		}
	}

	// 检查列
	for i := 0; i < 9; i++ {
		if s.Board[i][col] == num {
			return false
		}
	}

	// 检查3x3子网格
	boxRow, boxCol := 3*(row/3), 3*(col/3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if s.Board[boxRow+i][boxCol+j] == num {
				return false
			}
		}
	}

	return true
}

// generatePuzzle 根据难度级别从解决方案中移除数字
func (s *Sudoku) generatePuzzle() {
	// 根据难度级别确定要移除的数字数量
	var cellsToRemove int
	switch s.Difficulty {
	case Easy:
		cellsToRemove = 40 // 保留41个数字
	case Medium:
		cellsToRemove = 48 // 保留33个数字
	case Hard:
		cellsToRemove = 56 // 保留25个数字
	case Expert:
		cellsToRemove = 60 // 保留21个数字
	default:
		cellsToRemove = 40
	}

	// 标记所有单元格为非给定
	for i := 0; i < 81; i++ {
		s.GivenCells[i] = false
	}

	// 随机选择要保留的单元格
	copy(s.Board[:], s.Solution[:])
	cellsRemoved := 0

	for cellsRemoved < cellsToRemove {
		row := rand.Intn(9)
		col := rand.Intn(9)

		if s.Board[row][col] != 0 {
			// 暂时保存值
			temp := s.Board[row][col]
			s.Board[row][col] = 0

			// 检查移除后是否仍然有唯一解
			if s.hasUniqueSolution() {
				cellsRemoved++
			} else {
				// 如果解不唯一，恢复原值
				s.Board[row][col] = temp
			}
		}
	}

	// 标记剩余的数字为给定
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if s.Board[row][col] != 0 {
				s.GivenCells[row*9+col] = true
			}
		}
	}
}

// hasUniqueSolution 检查当前数独是否有唯一解
func (s *Sudoku) hasUniqueSolution() bool {
	// 创建一个临时棋盘进行复制
	tempBoard := s.Board
	count := 0
	s.countSolutions(tempBoard, &count)
	return count == 1
}

// countSolutions 计算数独的解的数量
func (s *Sudoku) countSolutions(board [9][9]int, count *int) {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if board[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if s.isValidForBoard(board, row, col, num) {
						board[row][col] = num
						s.countSolutions(board, count)

						// 如果已经找到两个解，可以提前返回
						if *count >= 2 {
							return
						}

						board[row][col] = 0
					}
				}
				return
			}
		}
	}
	*count++
}

// isValidForBoard 检查在指定棋盘的指定位置放置数字是否有效
func (s *Sudoku) isValidForBoard(board [9][9]int, row, col, num int) bool {
	// 检查行
	for j := 0; j < 9; j++ {
		if board[row][j] == num {
			return false
		}
	}

	// 检查列
	for i := 0; i < 9; i++ {
		if board[i][col] == num {
			return false
		}
	}

	// 检查3x3子网格
	boxRow, boxCol := 3*(row/3), 3*(col/3)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board[boxRow+i][boxCol+j] == num {
				return false
			}
		}
	}

	return true
}

// GetCellValue 获取指定位置的单元格值
func (s *Sudoku) GetCellValue(row, col int) int {
	return s.Board[row][col]
}

// SetCellValue 设置指定位置的单元格值
func (s *Sudoku) SetCellValue(row, col, value int) bool {
	// 检查是否是给定单元格
	if s.GivenCells[row*9+col] {
		return false
	}

	// 检查值是否有效
	if value != 0 && !s.isValid(row, col, value) {
		return false
	}

	s.Board[row][col] = value
	return true
}

// IsGivenCell 检查单元格是否是初始给定的
func (s *Sudoku) IsGivenCell(row, col int) bool {
	return s.GivenCells[row*9+col]
}

// IsCompleted 检查数独是否已完成
func (s *Sudoku) IsCompleted() bool {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if s.Board[row][col] == 0 {
				return false
			}
		}
	}
	return true
}

// GetHint 获取一个提示
func (s *Sudoku) GetHint() (int, int, int) {
	// 找到一个空单元格
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if s.Board[row][col] == 0 {
				return row, col, s.Solution[row][col]
			}
		}
	}
	return -1, -1, -1
}
