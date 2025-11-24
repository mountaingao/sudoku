package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"sudoku/core"
)

// CliSudokuApp 命令行数独应用结构体
type CliSudokuApp struct {
	GameManager *core.GameManager
	CurrentDiff string
	TimeElapsed int
	StartTime   time.Time
}

// NewCliSudokuApp 创建一个新的命令行数独应用实例
func NewCliSudokuApp() *CliSudokuApp {
	return &CliSudokuApp{
		GameManager: core.NewGameManager(),
		CurrentDiff: core.Easy,
		TimeElapsed: 0,
	}
}

// InitializeGame 初始化游戏
func (c *CliSudokuApp) InitializeGame() error {
	// 创建新的数独游戏
	sudoku, err := c.GameManager.StartNewGame(c.CurrentDiff)
	if err != nil {
		return fmt.Errorf("创建游戏失败: %v", err)
	}

	// 重置计时器
	c.TimeElapsed = 0
	c.StartTime = time.Now()

	// 显示游戏信息
	c.displayGameInfo()
	c.displaySudokuBoard(sudoku)

	return nil
}

// displayGameInfo 显示游戏信息
func (c *CliSudokuApp) displayGameInfo() {
	clearScreen()
	fmt.Println("=========== 数独游戏 - 命令行版 ===========")
	fmt.Printf("当前难度: %s\n", c.CurrentDiff)
	fmt.Println("========================================")
	fmt.Println("操作说明:")
	fmt.Println("  1. 输入 'move r c v' 放置数字 (r:行, c:列, v:值, 例如: move 1 1 5)")
	fmt.Println("  2. 输入 'hint' 获取提示")
	fmt.Println("  3. 输入 'new' 开始新游戏")
	fmt.Println("  4. 输入 'diff' 更改难度")
	fmt.Println("  5. 输入 'clear' 清空所有填入的数字")
	fmt.Println("  6. 输入 'answer' 查看答案")
	fmt.Println("  7. 输入 'stats' 查看统计信息")
	fmt.Println("  8. 输入 'help' 显示帮助信息")
	fmt.Println("  9. 输入 'quit' 退出游戏")
	fmt.Println("========================================")
}

// displaySudokuBoard 显示数独面板
func (c *CliSudokuApp) displaySudokuBoard(sudoku *core.Sudoku) {
	fmt.Println()
	fmt.Println("     1 2 3   4 5 6   7 8 9")
	fmt.Println("   +-------+-------+-------+")

	for row := 0; row < 9; row++ {
		fmt.Printf(" %d |", row+1)

		for col := 0; col < 9; col++ {
			value := sudoku.GetCellValue(row, col)
			if value != 0 {
				// 检查是否是给定的数字
				if sudoku.IsGivenCell(row, col) {
					fmt.Printf(" %d", value)
				} else {
					fmt.Printf("(%d)", value) // 括号表示用户填入的数字
				}
			} else {
				fmt.Printf(" .")
			}

			if col == 2 || col == 5 {
				fmt.Print(" |")
			} else if col == 8 {
				fmt.Println(" |")
			}
		}

		if row == 2 || row == 5 {
			fmt.Println("   +-------+-------+-------+")
		}
	}

	fmt.Println("   +-------+-------+-------+")
	fmt.Println()
	fmt.Printf("时间: %02d:%02d\n", c.TimeElapsed/60, c.TimeElapsed%60)
	fmt.Println("请输入命令: ")
}

// updateTimer 更新计时器
func (c *CliSudokuApp) updateTimer() {
	c.TimeElapsed = int(time.Since(c.StartTime).Seconds())
}

// handleMoveCommand 处理移动命令
func (c *CliSudokuApp) handleMoveCommand(cmd string) error {
	parts := strings.Split(cmd, " ")
	if len(parts) != 4 {
		return fmt.Errorf("命令格式错误，请使用 'move r c v' 格式")
	}

	row, err := strconv.Atoi(parts[1])
	if err != nil || row < 1 || row > 9 {
		return fmt.Errorf("行号必须是1-9之间的数字")
	}

	col, err := strconv.Atoi(parts[2])
	if err != nil || col < 1 || col > 9 {
		return fmt.Errorf("列号必须是1-9之间的数字")
	}

	value, err := strconv.Atoi(parts[3])
	if err != nil || value < 0 || value > 9 {
		return fmt.Errorf("值必须是0-9之间的数字，0表示清空")
	}

	// 转换为内部索引（0-based）
	err = c.GameManager.MakeMove(row-1, col-1, value)
	if err != nil {
		return err
	}

	// 检查游戏是否完成
	if c.GameManager.GetCurrentState() == core.GameStateCompleted {
		// 更新统计信息
		c.GameManager.CompleteGame(int64(c.TimeElapsed))
		fmt.Println("\n恭喜！你完成了这个数独游戏！")
		fmt.Printf("用时: %02d:%02d\n", c.TimeElapsed/60, c.TimeElapsed%60)
		c.showStatistics()
		return nil
	}

	return nil
}

// handleHintCommand 处理提示命令
func (c *CliSudokuApp) handleHintCommand() error {
	hint, err := c.GameManager.GetHint()
	if err != nil {
		return fmt.Errorf("获取提示失败: %v", err)
	}

	if hint != nil {
		// 显示提示
		c.GameManager.MakeMove(hint.Row, hint.Col, hint.Value)
		fmt.Printf("\n提示: 在位置 (%d, %d) 填入数字 %d\n", hint.Row+1, hint.Col+1, hint.Value)
		fmt.Printf("提示策略: %s\n", hint.Strategy)
		fmt.Printf("解释: %s\n", hint.Explanation)
		return nil
	}

	return fmt.Errorf("无法获取提示")
}

// changeDifficulty 更改难度
func (c *CliSudokuApp) changeDifficulty() {
	fmt.Println("\n请选择难度:")
	fmt.Println("1. 入门 (Easy)")
	fmt.Println("2. 中级 (Medium)")
	fmt.Println("3. 高级 (Hard)")
	fmt.Println("4. 专家 (Expert)")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("请输入选择 (1-4): ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	switch choice {
	case "1":
		c.CurrentDiff = core.Easy
	case "2":
		c.CurrentDiff = core.Medium
	case "3":
		c.CurrentDiff = core.Hard
	case "4":
		c.CurrentDiff = core.Expert
	default:
		fmt.Println("无效选择，保持当前难度")
		return
	}

	c.GameManager.SetDifficulty(c.CurrentDiff)
	fmt.Printf("难度已更改为: %s\n", c.CurrentDiff)
}

// showStatistics 显示统计信息
func (c *CliSudokuApp) showStatistics() {
	stats := c.GameManager.GetStatistics()

	fmt.Println("\n=========== 游戏统计 ===========")
	fmt.Printf("总游戏次数: %d\n", stats.GamesPlayed)
	fmt.Printf("完成游戏次数: %d\n", stats.GamesCompleted)
	fmt.Printf("总游戏时间: %d分钟\n\n", stats.TimeSpent/60)

	// 各难度统计
	for _, diff := range []string{core.Easy, core.Medium, core.Hard, core.Expert} {
		diffStat := stats.DifficultyStats[diff]
		fmt.Printf("%s级别:\n", diff)
		fmt.Printf("  游戏次数: %d\n", diffStat.GamesPlayed)
		fmt.Printf("  完成次数: %d\n", diffStat.GamesCompleted)
		if diffStat.BestTime > 0 {
			fmt.Printf("  最佳时间: %d分%d秒\n\n",
				diffStat.BestTime/60, diffStat.BestTime%60)
		} else {
			fmt.Printf("  最佳时间: 暂无\n\n")
		}
	}

	fmt.Println("按Enter键继续...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

// showHelp 显示帮助信息
func (c *CliSudokuApp) showHelp() {
	helpText := "\n数独游戏规则:\n\n"
	helpText += "1. 在9x9的网格中填入数字1-9\n"
	helpText += "2. 每行、每列和每个3x3的子网格中不能有重复的数字\n\n"
	helpText += "操作命令:\n"
	helpText += "  move r c v  - 在指定位置放置数字 (r:行, c:列, v:值)\n"
	helpText += "  hint        - 获取解题提示\n"
	helpText += "  new         - 开始新游戏\n"
	helpText += "  diff        - 更改难度\n"
	helpText += "  clear       - 清空所有填入的数字\n"
	helpText += "  answer      - 查看答案\n"
	helpText += "  stats       - 查看统计信息\n"
	helpText += "  help        - 显示此帮助信息\n"
	helpText += "  quit        - 退出游戏\n"

	fmt.Println(helpText)
	fmt.Println("按Enter键继续...")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

// clearScreen 清屏
func clearScreen() {
	// 简单的清屏实现
	fmt.Print("\033[H\033[2J")
}

func main() {
	// 创建命令行数独应用
	app := NewCliSudokuApp()

	// 初始化游戏
	if err := app.InitializeGame(); err != nil {
		fmt.Printf("初始化游戏失败: %v\n", err)
		return
	}

	// 创建读取器
	reader := bufio.NewReader(os.Stdin)

	// 主循环
	for {
		// 读取命令
		cmd, _ := reader.ReadString('\n')
		cmd = strings.TrimSpace(strings.ToLower(cmd))

		// 更新计时器
		app.updateTimer()

		// 处理命令
		switch {
		case cmd == "quit" || cmd == "q":
			fmt.Println("谢谢游玩！再见！")
			return
		case cmd == "new":
			if err := app.InitializeGame(); err != nil {
				fmt.Printf("%v\n", err)
			}
		case cmd == "hint":
			if err := app.handleHintCommand(); err != nil {
				fmt.Printf("%v\n", err)
			}
		case cmd == "diff":
			app.changeDifficulty()
		case cmd == "clear":
			sudoku := app.GameManager.GetCurrentGame()
			if sudoku != nil {
				for row := 0; row < 9; row++ {
					for col := 0; col < 9; col++ {
						if !sudoku.IsGivenCell(row, col) {
							app.GameManager.MakeMove(row, col, 0)
						}
					}
				}
				fmt.Println("已清空所有填入的数字")
			}
		case cmd == "answer":
			sudoku := app.GameManager.GetCurrentGame()
			if sudoku != nil {
				fmt.Println("\n完整答案:")
				clearScreen()
				app.displayGameInfo()
				// 显示答案
				fmt.Println()
				fmt.Println("     1 2 3   4 5 6   7 8 9")
				fmt.Println("   +-------+-------+-------+")

				for row := 0; row < 9; row++ {
					fmt.Printf(" %d |", row+1)

					for col := 0; col < 9; col++ {
						value := sudoku.Solution[row][col]
						fmt.Printf(" %d", value)

						if col == 2 || col == 5 {
							fmt.Print(" |")
						} else if col == 8 {
							fmt.Println(" |")
						}
					}

					if row == 2 || row == 5 {
						fmt.Println("   +-------+-------+-------+")
					}
				}

				fmt.Println("   +-------+-------+-------+")
				fmt.Println("\n按Enter键返回游戏...")
				reader.ReadString('\n')
			}
		case cmd == "stats":
			app.showStatistics()
		case cmd == "help":
			app.showHelp()
		case strings.HasPrefix(cmd, "move"):
			if err := app.handleMoveCommand(cmd); err != nil {
				fmt.Printf("%v\n", err)
			}
		default:
			fmt.Println("未知命令，请输入 'help' 查看可用命令")
		}

		// 重新显示游戏界面
		if app.GameManager.GetCurrentState() == core.GameStatePlaying {
			sudoku := app.GameManager.GetCurrentGame()
			if sudoku != nil {
				app.displayGameInfo()
				app.displaySudokuBoard(sudoku)
			}
		}
	}
}
