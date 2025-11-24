package core

import "fmt"

// Hint 提示结构体
type Hint struct {
	Row         int    // 提示的行位置
	Col         int    // 提示的列位置
	Value       int    // 提示的数字值
	Strategy    string // 使用的解题策略
	Explanation string // 提示的解释
}

// HintSystem 提示系统
type HintSystem struct {
	Sudoku *Sudoku // 关联的数独游戏
}

// NewHintSystem 创建一个新的提示系统实例
func NewHintSystem(sudoku *Sudoku) *HintSystem {
	return &HintSystem{
		Sudoku: sudoku,
	}
}

// GetHint 根据当前难度级别获取适当的提示
func (hs *HintSystem) GetHint() *Hint {
	switch hs.Sudoku.Difficulty {
	case Easy:
		return hs.getEasyHint()
	case Medium:
		return hs.getMediumHint()
	case Hard:
		return hs.getHardHint()
	case Expert:
		return hs.getExpertHint()
	default:
		return hs.getEasyHint()
	}
}

// getEasyHint 为入门级别玩家提供简单的提示
// 主要提示：唯一候选数、行/列/宫唯一数字
func (hs *HintSystem) getEasyHint() *Hint {
	// 1. 检查唯一候选数（只有一个可能的数字）
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if hs.Sudoku.Board[row][col] == 0 {
				candidates := hs.getCandidates(row, col)
				if len(candidates) == 1 {
					value := candidates[0]
					return &Hint{
						Row:      row,
						Col:      col,
						Value:    value,
						Strategy: "唯一候选数",
						Explanation: fmt.Sprintf("在第%d行第%d列的位置，唯一可能的数字是%d，因为该行、列和3x3宫中的其他数字排除了所有其他可能性。",
							row+1, col+1, value),
					}
				}
			}
		}
	}

	// 2. 检查行中唯一可能的位置
	for row := 0; row < 9; row++ {
		for num := 1; num <= 9; num++ {
			pos := hs.getRowPossiblePositions(row, num)
			if len(pos) == 1 {
				col := pos[0]
				return &Hint{
					Row:      row,
					Col:      col,
					Value:    num,
					Strategy: "行唯一位置",
					Explanation: fmt.Sprintf("数字%d在第%d行只能放在第%d列，因为该行的其他位置都不能放置这个数字。",
						num, row+1, col+1),
				}
			}
		}
	}

	// 3. 检查列中唯一可能的位置
	for col := 0; col < 9; col++ {
		for num := 1; num <= 9; num++ {
			pos := hs.getColPossiblePositions(col, num)
			if len(pos) == 1 {
				row := pos[0]
				return &Hint{
					Row:      row,
					Col:      col,
					Value:    num,
					Strategy: "列唯一位置",
					Explanation: fmt.Sprintf("数字%d在第%d列只能放在第%d行，因为该列的其他位置都不能放置这个数字。",
						num, col+1, row+1),
				}
			}
		}
	}

	// 4. 检查3x3宫中唯一可能的位置
	for box := 0; box < 9; box++ {
		for num := 1; num <= 9; num++ {
			pos := hs.getBoxPossiblePositions(box, num)
			if len(pos) == 1 {
				row, col := pos[0][0], pos[0][1]
				return &Hint{
					Row:      row,
					Col:      col,
					Value:    num,
					Strategy: "宫唯一位置",
					Explanation: fmt.Sprintf("数字%d在第%d个3x3宫（左上开始计数）只能放在第%d行第%d列，因为该宫中的其他位置都不能放置这个数字。",
						num, box+1, row+1, col+1),
				}
			}
		}
	}

	// 如果没有简单提示，返回完整提示
	row, col, value := hs.Sudoku.GetHint()
	return &Hint{
		Row:         row,
		Col:         col,
		Value:       value,
		Strategy:    "直接提示",
		Explanation: fmt.Sprintf("第%d行第%d列的正确数字是%d。", row+1, col+1, value),
	}
}

// getMediumHint 为中级玩家提供提示
// 包括入门级提示和区块排除法
func (hs *HintSystem) getMediumHint() *Hint {
	// 先尝试入门级的提示
	hint := hs.getEasyHint()
	if hint.Strategy != "直接提示" {
		return hint
	}

	// 尝试区块排除法
	for num := 1; num <= 9; num++ {
		// 检查每一行中的区块
		for row := 0; row < 9; row++ {
			for boxCol := 0; boxCol < 3; boxCol++ {
				// 检查数字num是否只能在该行的特定3x3宫中
				boxPossible := false
				otherPossible := false

				for col := 0; col < 9; col++ {
					if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
						if col/3 == boxCol {
							boxPossible = true
						} else {
							otherPossible = true
							break
						}
					}
				}

				if boxPossible && !otherPossible {
					// 找到在该区块中可能的位置
					for col := boxCol * 3; col < (boxCol+1)*3; col++ {
						if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
							return &Hint{
								Row:      row,
								Col:      col,
								Value:    num,
								Strategy: "区块排除法",
								Explanation: fmt.Sprintf("数字%d在第%d行只能出现在第%d个3x3宫中，因此可以排除其他宫中的可能性。",
									num, row+1, (row/3)*3+boxCol+1),
							}
						}
					}
				}
			}
		}

		// 检查每一列中的区块
		for col := 0; col < 9; col++ {
			for boxRow := 0; boxRow < 3; boxRow++ {
				// 检查数字num是否只能在该列的特定3x3宫中
				boxPossible := false
				otherPossible := false

				for row := 0; row < 9; row++ {
					if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
						if row/3 == boxRow {
							boxPossible = true
						} else {
							otherPossible = true
							break
						}
					}
				}

				if boxPossible && !otherPossible {
					// 找到在该区块中可能的位置
					for row := boxRow * 3; row < (boxRow+1)*3; row++ {
						if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
							return &Hint{
								Row:      row,
								Col:      col,
								Value:    num,
								Strategy: "区块排除法",
								Explanation: fmt.Sprintf("数字%d在第%d列只能出现在第%d个3x3宫中，因此可以排除其他宫中的可能性。",
									num, col+1, boxRow*3+(col/3)+1),
							}
						}
					}
				}
			}
		}
	}

	// 如果没有找到区块排除提示，返回直接提示
	row, col, value := hs.Sudoku.GetHint()
	return &Hint{
		Row:         row,
		Col:         col,
		Value:       value,
		Strategy:    "直接提示",
		Explanation: fmt.Sprintf("第%d行第%d列的正确数字是%d。", row+1, col+1, value),
	}
}

// getHardHint 为高级玩家提供提示
// 包括中级提示和隐性数对、隐性三链数
func (hs *HintSystem) getHardHint() *Hint {
	// 先尝试中级的提示
	hint := hs.getMediumHint()
	if hint.Strategy != "直接提示" {
		return hint
	}

	// 尝试隐性数对
	for row := 0; row < 9; row++ {
		hint := hs.findHiddenPairInRow(row)
		if hint != nil {
			return hint
		}
	}

	for col := 0; col < 9; col++ {
		hint := hs.findHiddenPairInCol(col)
		if hint != nil {
			return hint
		}
	}

	for box := 0; box < 9; box++ {
		hint := hs.findHiddenPairInBox(box)
		if hint != nil {
			return hint
		}
	}

	// 如果没有找到高级提示，返回直接提示
	row, col, value := hs.Sudoku.GetHint()
	return &Hint{
		Row:         row,
		Col:         col,
		Value:       value,
		Strategy:    "直接提示",
		Explanation: fmt.Sprintf("第%d行第%d列的正确数字是%d。", row+1, col+1, value),
	}
}

// getExpertHint 为专家级玩家提供提示
// 包括高级提示和X-Wing、Swordfish等高级技巧
func (hs *HintSystem) getExpertHint() *Hint {
	// 先尝试高级的提示
	hint := hs.getHardHint()
	if hint.Strategy != "直接提示" {
		return hint
	}

	// 尝试X-Wing技巧
	for num := 1; num <= 9; num++ {
		hint := hs.findXWing(num)
		if hint != nil {
			return hint
		}
	}

	// 如果没有找到专家级提示，返回直接提示
	row, col, value := hs.Sudoku.GetHint()
	return &Hint{
		Row:         row,
		Col:         col,
		Value:       value,
		Strategy:    "直接提示",
		Explanation: fmt.Sprintf("第%d行第%d列的正确数字是%d。", row+1, col+1, value),
	}
}

// 辅助方法

// getCandidates 获取指定位置可能的数字列表
func (hs *HintSystem) getCandidates(row, col int) []int {
	var candidates []int
	for num := 1; num <= 9; num++ {
		if hs.isValid(row, col, num) {
			candidates = append(candidates, num)
		}
	}
	return candidates
}

// isValid 检查在指定位置放置数字是否有效
func (hs *HintSystem) isValid(row, col, num int) bool {
	return hs.Sudoku.isValid(row, col, num)
}

// getRowPossiblePositions 获取数字在指定行可能的位置
func (hs *HintSystem) getRowPossiblePositions(row, num int) []int {
	var positions []int
	for col := 0; col < 9; col++ {
		if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
			positions = append(positions, col)
		}
	}
	return positions
}

// getColPossiblePositions 获取数字在指定列可能的位置
func (hs *HintSystem) getColPossiblePositions(col, num int) []int {
	var positions []int
	for row := 0; row < 9; row++ {
		if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
			positions = append(positions, row)
		}
	}
	return positions
}

// getBoxPossiblePositions 获取数字在指定3x3宫可能的位置
func (hs *HintSystem) getBoxPossiblePositions(box, num int) [][2]int {
	var positions [][2]int
	rowStart := (box / 3) * 3
	colStart := (box % 3) * 3

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			row := rowStart + i
			col := colStart + j
			if hs.Sudoku.Board[row][col] == 0 && hs.isValid(row, col, num) {
				positions = append(positions, [2]int{row, col})
			}
		}
	}
	return positions
}

// findHiddenPairInRow 在指定行中查找隐性数对
func (hs *HintSystem) findHiddenPairInRow(row int) *Hint {
	// 简化版：查找两个数字只在两个单元格中出现

	for num1 := 1; num1 <= 9; num1++ {
		for num2 := num1 + 1; num2 <= 9; num2++ {
			var cells []int
			for col := 0; col < 9; col++ {
				if hs.Sudoku.Board[row][col] == 0 {
					candidates := hs.getCandidates(row, col)
					// 检查是否只包含这两个数字
					if len(candidates) >= 2 {
						hasNum1 := false
						hasNum2 := false
						for _, c := range candidates {
							if c == num1 {
								hasNum1 = true
							} else if c == num2 {
								hasNum2 = true
							}
						}
						if hasNum1 && hasNum2 {
							cells = append(cells, col)
						}
					}
				}
			}
			if len(cells) == 2 {
				// 找到隐性数对
				col1, col2 := cells[0], cells[1]
				row1, col1 := row, col1
				value := hs.Sudoku.Solution[row1][col1]
				return &Hint{
					Row:      row1,
					Col:      col1,
					Value:    value,
					Strategy: "隐性数对",
					Explanation: fmt.Sprintf("在行%d中发现数字%d和%d的隐性数对，它们只能出现在第%d列和第%d列，因此这两个位置只能填这两个数字。",
						row+1, num1, num2, col1+1, col2+1),
				}
			}
		}
	}
	return nil
}

// findHiddenPairInCol 在指定列中查找隐性数对
func (hs *HintSystem) findHiddenPairInCol(col int) *Hint {
	// 简化版：查找两个数字只在两个单元格中出现
	for num1 := 1; num1 <= 9; num1++ {
		for num2 := num1 + 1; num2 <= 9; num2++ {
			var cells []int
			for row := 0; row < 9; row++ {
				if hs.Sudoku.Board[row][col] == 0 {
					candidates := hs.getCandidates(row, col)
					// 检查是否只包含这两个数字
					if len(candidates) >= 2 {
						hasNum1 := false
						hasNum2 := false
						for _, c := range candidates {
							if c == num1 {
								hasNum1 = true
							} else if c == num2 {
								hasNum2 = true
							}
						}
						if hasNum1 && hasNum2 {
							cells = append(cells, row)
						}
					}
				}
			}
			if len(cells) == 2 {
				// 找到隐性数对
				row1, row2 := cells[0], cells[1]
				row, col1 := row1, col
				value := hs.Sudoku.Solution[row][col1]
				return &Hint{
					Row:      row,
					Col:      col1,
					Value:    value,
					Strategy: "隐性数对",
					Explanation: fmt.Sprintf("在列%d中发现数字%d和%d的隐性数对，它们只能出现在第%d行和第%d行，因此这两个位置只能填这两个数字。",
						col+1, num1, num2, row1+1, row2+1),
				}
			}
		}
	}
	return nil
}

// findHiddenPairInBox 在指定3x3宫中查找隐性数对
func (hs *HintSystem) findHiddenPairInBox(box int) *Hint {
	rowStart := (box / 3) * 3
	colStart := (box % 3) * 3

	for num1 := 1; num1 <= 9; num1++ {
		for num2 := num1 + 1; num2 <= 9; num2++ {
			var cells [][2]int
			for i := 0; i < 3; i++ {
				for j := 0; j < 3; j++ {
					row := rowStart + i
					col := colStart + j
					if hs.Sudoku.Board[row][col] == 0 {
						candidates := hs.getCandidates(row, col)
						if len(candidates) >= 2 {
							hasNum1 := false
							hasNum2 := false
							for _, c := range candidates {
								if c == num1 {
									hasNum1 = true
								} else if c == num2 {
									hasNum2 = true
								}
							}
							if hasNum1 && hasNum2 {
								cells = append(cells, [2]int{row, col})
							}
						}
					}
				}
			}
			if len(cells) == 2 {
				// 找到隐性数对
				row, col := cells[0][0], cells[0][1]
				value := hs.Sudoku.Solution[row][col]
				return &Hint{
					Row:      row,
					Col:      col,
					Value:    value,
					Strategy: "隐性数对",
					Explanation: fmt.Sprintf("在第%d个3x3宫中发现数字%d和%d的隐性数对，它们只能出现在第%d行第%d列和第%d行第%d列，因此这两个位置只能填这两个数字。",
						box+1, num1, num2, cells[0][0]+1, cells[0][1]+1, cells[1][0]+1, cells[1][1]+1),
				}
			}
		}
	}
	return nil
}

// findXWing 查找X-Wing模式
func (hs *HintSystem) findXWing(num int) *Hint {
	// 简化版：查找两行两列形成的矩形，数字num只能在矩形的四个角
	rowsWithTwoPositions := make(map[int][]int)

	// 找出只有两个可能位置的行
	for row := 0; row < 9; row++ {
		positions := hs.getRowPossiblePositions(row, num)
		if len(positions) == 2 {
			rowsWithTwoPositions[row] = positions
		}
	}

	// 查找是否有两行共享相同的两个列位置
	for row1, cols1 := range rowsWithTwoPositions {
		for row2, cols2 := range rowsWithTwoPositions {
			if row1 < row2 && len(cols1) == 2 && len(cols2) == 2 &&
				cols1[0] == cols2[0] && cols1[1] == cols2[1] {
				// 找到X-Wing
				// 检查这两个列在其他行中是否有该数字的候选
				for checkRow := 0; checkRow < 9; checkRow++ {
					if checkRow != row1 && checkRow != row2 {
						for _, col := range cols1 {
							if hs.Sudoku.Board[checkRow][col] == 0 && hs.isValid(checkRow, col, num) {
								// 可以排除这个位置的num
								row, col := checkRow, col
								value := hs.Sudoku.Solution[row][col]
								return &Hint{
									Row:      row,
									Col:      col,
									Value:    value,
									Strategy: "X-Wing",
									Explanation: fmt.Sprintf("发现X-Wing模式：数字%d在第%d行和第%d行只能出现在第%d列和第%d列，形成一个矩形。因此在这两个列的其他行中可以排除数字%d。",
										num, row1+1, row2+1, cols1[0]+1, cols1[1]+1, num),
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}
