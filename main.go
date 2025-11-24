package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"sudoku/core"
)

// SudokuApp 数独应用结构体
type SudokuApp struct {
	MainWindow   *walk.MainWindow
	GameManager  *core.GameManager
	Cells        [9][9]*walk.LineEdit
	CurrentDiff  string
	Difficulty   *walk.ComboBox
	StatusLabel  *walk.Label
	TimerLabel   *walk.Label
	TimeElapsed  int
	ticker       *time.Ticker
	StartTime    time.Time
	timerStopped bool
}

// NewSudokuApp 创建一个新的数独应用实例
func NewSudokuApp() *SudokuApp {
	return &SudokuApp{
		GameManager:  core.NewGameManager(),
		CurrentDiff:  core.Easy,
		TimeElapsed:  0,
		timerStopped: true,
	}
}

// InitializeGame 初始化游戏
func (s *SudokuApp) InitializeGame() {
	log.Println("开始初始化游戏")
	log.Printf("当前难度: %s\n", s.CurrentDiff)
	// 停止旧的计时器
	if s.ticker != nil {
		s.ticker.Stop()
		s.timerStopped = true
	}

	// 创建新的数独游戏
	log.Println("创建新的数独游戏")
	sudoku, err := s.GameManager.StartNewGame(s.CurrentDiff)
	if err != nil {
		errMsg := fmt.Sprintf("错误：%v", err)
		log.Printf("创建游戏失败: %v\n", err)
		s.StatusLabel.SetText(errMsg)
		return
	}
	log.Println("数独游戏创建成功")

	// 重置计时器
	s.TimeElapsed = 0
	s.StartTime = time.Now()

	// 更新计时器显示
	s.updateTimer()

	// 更新状态标签
	s.StatusLabel.SetText(fmt.Sprintf("当前难度：%s - 准备就绪", s.CurrentDiff))

	// 填充数独面板
	s.fillSudokuBoard(sudoku)

	// 启动计时器
	log.Println("启动计时器")
	s.startTimer()
}

// fillSudokuBoard 填充数独面板
func (s *SudokuApp) fillSudokuBoard(sudoku *core.Sudoku) {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			value := sudoku.GetCellValue(row, col)
			cell := s.Cells[row][col]

			if value != 0 {
				// 给定的数字
				cell.SetText(fmt.Sprintf("%d", value))
				cell.SetEnabled(false)
				cell.SetReadOnly(true)
				font, _ := walk.NewFont("Arial", 10, walk.FontBold)
				cell.SetFont(font)
				cell.SetTextColor(walk.RGB(0, 0, 0))
			} else {
				// 空白单元格
				cell.SetText("")
				cell.SetEnabled(true)
				cell.SetReadOnly(false)
				font, _ := walk.NewFont("Arial", 10, 0)
				cell.SetFont(font)
				cell.SetTextColor(walk.RGB(0, 0, 255))
			}

			// 背景色通过Style实现，暂时省略
		}
	}
}

// startTimer 启动计时器
func (s *SudokuApp) startTimer() {
	// 停止可能存在的旧计时器
	if s.ticker != nil {
		s.ticker.Stop()
	}

	// 创建一个ticker，每秒触发一次
	s.ticker = time.NewTicker(time.Second)
	s.timerStopped = false

	go func() {
		for range s.ticker.C {
			if !s.timerStopped {
				s.TimeElapsed++
				s.MainWindow.Synchronize(func() {
					s.updateTimer()
				})
			}
		}
	}()
}

// updateTimer 更新计时器显示
func (s *SudokuApp) updateTimer() {
	minutes := s.TimeElapsed / 60
	seconds := s.TimeElapsed % 60
	s.TimerLabel.SetText(fmt.Sprintf("%02d:%02d", minutes, seconds))
}

// stopTimer 停止计时器
func (s *SudokuApp) stopTimer() {
	s.timerStopped = true
	if s.ticker != nil {
		s.ticker.Stop()
	}
}

// showStatistics 显示游戏统计信息
func (s *SudokuApp) showStatistics() {
	stats := s.GameManager.GetStatistics()
	var statsText string

	// 格式化统计信息
	statsText = fmt.Sprintf("游戏统计：\n\n")
	statsText += fmt.Sprintf("总游戏次数：%d\n", stats.GamesPlayed)
	statsText += fmt.Sprintf("完成游戏次数：%d\n", stats.GamesCompleted)
	statsText += fmt.Sprintf("总游戏时间：%d分钟\n\n", stats.TimeSpent/60)

	// 各难度统计
	for _, diff := range []string{core.Easy, core.Medium, core.Hard, core.Expert} {
		diffStat := stats.DifficultyStats[diff]
		diffText := diff
		switch diff {
		case core.Easy:
			diffText = "入门"
		case core.Medium:
			diffText = "中级"
		case core.Hard:
			diffText = "高级"
		case core.Expert:
			diffText = "专家"
		}

		statsText += fmt.Sprintf("%s级别：\n", diffText)
		statsText += fmt.Sprintf("  游戏次数：%d\n", diffStat.GamesPlayed)
		statsText += fmt.Sprintf("  完成次数：%d\n", diffStat.GamesCompleted)
		if diffStat.BestTime > 0 {
			statsText += fmt.Sprintf("  最佳时间：%d分%d秒\n",
				diffStat.BestTime/60, diffStat.BestTime%60)
		} else {
			statsText += fmt.Sprintf("  最佳时间：暂无\n")
		}
		statsText += fmt.Sprintf("\n")
	}

	// 创建并显示统计信息对话框
	walk.MsgBox(s.MainWindow, "游戏统计", statsText, walk.MsgBoxOK)
}

// showHelp 显示帮助信息
func (s *SudokuApp) showHelp() {
	helpText := "数独游戏规则：\n\n"
	helpText += "1. 在9x9的网格中填入数字1-9\n"
	helpText += "2. 每行、每列和每个3x3的子网格中不能有重复的数字\n"
	helpText += "3. 游戏有四个难度级别：入门、中级、高级和专家\n\n"
	helpText += "难度说明：\n"
	helpText += "- 入门：适合初学者，提供大量提示和简单解题策略\n"
	helpText += "- 中级：需要掌握基本技巧，如区块排除法\n"
	helpText += "- 高级：需要运用隐性数对等进阶技巧\n"
	helpText += "- 专家：需要掌握X-Wing等高级解题技巧\n\n"
	helpText += "游戏操作：\n"
	helpText += "- 点击'新游戏'开始一个新的数独游戏\n"
	helpText += "- 点击'提示'获取解题提示和策略说明\n"
	helpText += "- 点击'暂停/继续'可以暂停或恢复游戏\n"
	helpText += "- 点击'清空'清除所有你填入的数字\n"
	helpText += "- 点击'查看答案'可以查看完整解决方案\n\n"
	helpText += "祝你游戏愉快！"

	walk.MsgBox(s.MainWindow, "游戏帮助", helpText, walk.MsgBoxOK)
}

func main() {
	// 设置日志文件
	logPath := filepath.Join(os.Getenv("TEMP"), "sudoku_debug.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
		fmt.Printf("日志文件路径: %s\n", logPath)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Printf("日志文件创建成功: %s\n", logPath)
	}

	log.Println("程序启动中...")
	// 确保控制台输出可见
	fmt.Println("数独游戏启动中...")
	fmt.Println("按Ctrl+C退出")

	// 检查Walk库是否初始化
	log.Println("检查Walk库初始化...")
	// 创建数独应用
	app := NewSudokuApp()
	log.Println("数独应用创建成功")

	// 难度选项
	diffOptions := []string{"入门 (Easy)", "中级 (Medium)", "高级 (Hard)", "专家 (Expert)"}

	// 创建9x9的单元格数组
	cells := [9][9]*walk.LineEdit{}
	cellWidgets := make([]Widget, 0, 81)

	log.Println("准备创建主窗口...")
	fmt.Println("准备创建主窗口...")
	// 创建主窗口
	mw := MainWindow{
		Title:   "数独游戏 - 入门到精通",
		MinSize: Size{Width: 600, Height: 700},
		Layout:  VBox{},
		Children: []Widget{
			// 控制区
			Composite{
				Layout: Grid{Columns: 5, Spacing: 5, Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
				Children: []Widget{
					Label{Text: "难度选择:"},
					ComboBox{
						AssignTo: &app.Difficulty,
						Model:    diffOptions,
						Value:    0,
						OnTextChanged: func() {
							switch app.Difficulty.Text() {
							case "入门 (Easy)":
								app.CurrentDiff = core.Easy
							case "中级 (Medium)":
								app.CurrentDiff = core.Medium
							case "高级 (Hard)":
								app.CurrentDiff = core.Hard
							case "专家 (Expert)":
								app.CurrentDiff = core.Expert
							}
							app.GameManager.SetDifficulty(app.CurrentDiff)
						},
					},
					PushButton{
						Text: "新游戏",
						OnClicked: func() {
							// 询问是否确认开始新游戏
							if app.GameManager.GetCurrentState() == core.GameStatePlaying {
								result := walk.MsgBox(app.MainWindow, "确认", "当前游戏尚未完成，确定要开始新游戏吗？", walk.MsgBoxYesNo)
								if result != walk.DlgCmdYes {
									return
								}
							}
							app.InitializeGame()
						},
					},
					PushButton{
						Text: "提示",
						OnClicked: func() {
							hint, err := app.GameManager.GetHint()
							if err != nil {
								app.StatusLabel.SetText(fmt.Sprintf("无法获取提示：%v", err))
								return
							}

							if hint != nil {
								// 显示提示
								app.Cells[hint.Row][hint.Col].SetText(fmt.Sprintf("%d", hint.Value))
								app.GameManager.MakeMove(hint.Row, hint.Col, hint.Value)

								// 显示提示策略和解释
								hintText := fmt.Sprintf("提示策略: %s\n\n解释: %s", hint.Strategy, hint.Explanation)
								walk.MsgBox(app.MainWindow, "提示", hintText, walk.MsgBoxOK)

								// 检查游戏是否完成
								if app.GameManager.GetCurrentState() == core.GameStateCompleted {
									// 计算用时
									timeSpent := time.Since(app.StartTime).Seconds()
									// 更新统计信息
									app.GameManager.CompleteGame(int64(math.Round(timeSpent)))

									app.StatusLabel.SetText(fmt.Sprintf("恭喜！你完成了这个%s级别的数独游戏！用时：%s",
										app.CurrentDiff, app.TimerLabel.Text()))

									// 停止计时器
									app.stopTimer()

									// 显示统计信息
									app.showStatistics()
								}
							}
						},
					},
					PushButton{
						Text: "暂停/继续",
						OnClicked: func() {
							if app.GameManager.GetCurrentState() == core.GameStatePlaying {
								app.GameManager.PauseGame()
								app.StatusLabel.SetText("游戏已暂停")
								// 停止计时器
								app.stopTimer()
							} else if app.GameManager.GetCurrentState() == core.GameStatePaused {
								app.GameManager.ResumeGame()
								app.StatusLabel.SetText(fmt.Sprintf("当前难度：%s - 游戏继续", app.CurrentDiff))
								// 重新启动计时器
								app.startTimer()
							}
						},
					},
				},
			},
			Composite{
				Layout: Grid{Columns: 3, Spacing: 5, Margins: Margins{Left: 10, Right: 10}},
				Children: []Widget{
					PushButton{
						Text: "清空",
						OnClicked: func() {
							if app.GameManager.GetCurrentState() != core.GameStatePlaying {
								app.StatusLabel.SetText("游戏未在进行中")
								return
							}

							sudoku := app.GameManager.GetCurrentGame()
							if sudoku == nil {
								return
							}

							// 清空所有非给定的单元格
							for row := 0; row < 9; row++ {
								for col := 0; col < 9; col++ {
									if !sudoku.IsGivenCell(row, col) {
										app.GameManager.MakeMove(row, col, 0)
										app.Cells[row][col].SetText("")
									}
								}
							}
							app.StatusLabel.SetText("已清空所有填入的数字")
						},
					},
					PushButton{
						Text: "查看答案",
						OnClicked: func() {
							if app.GameManager.GetCurrentState() != core.GameStatePlaying {
								app.StatusLabel.SetText("游戏未在进行中")
								return
							}

							sudoku := app.GameManager.GetCurrentGame()
							if sudoku == nil {
								return
							}

							// 显示确认对话框
							result := walk.MsgBox(app.MainWindow, "确认", "确定要查看答案吗？这将结束当前游戏。", walk.MsgBoxYesNo)
							if result == walk.DlgCmdYes {
								// 显示完整答案
								for row := 0; row < 9; row++ {
									for col := 0; col < 9; col++ {
										value := sudoku.Solution[row][col]
										app.Cells[row][col].SetText(fmt.Sprintf("%d", value))
										// 设置颜色为绿色表示答案
										app.Cells[row][col].SetTextColor(walk.RGB(0, 128, 0))
									}
								}
								app.StatusLabel.SetText("已显示完整答案")
								// 停止计时器
								app.stopTimer()
								// 更新游戏状态
								app.GameManager.QuitGame()
							}
						},
					},
					PushButton{
						Text: "帮助",
						OnClicked: func() {
							app.showHelp()
						},
					},
				},
			},
			// 状态栏
			Composite{
				Layout: HBox{Spacing: 10, Margins: Margins{Left: 10, Right: 10}},
				Children: []Widget{
					Label{Text: "时间:"},
					Label{
						AssignTo: &app.TimerLabel,
						Text:     "00:00",
					},
					Label{AssignTo: &app.StatusLabel, Text: "准备开始游戏"},
				},
			},
			// 数独网格
			Composite{
				Layout: Grid{Columns: 9, Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
				Children: func() []Widget {
					// 创建9x9的输入框
					for row := 0; row < 9; row++ {
						for col := 0; col < 9; col++ {
							row, col := row, col // 捕获循环变量

							// 创建单元格
							le := LineEdit{
								AssignTo:  &cells[row][col],
								MaxLength: 1,
								Alignment: AlignHCenterVCenter,
								MinSize:   Size{Width: 40, Height: 40},
								OnTextChanged: func() {
									if app.GameManager.GetCurrentState() != core.GameStatePlaying {
										return
									}

									text := cells[row][col].Text()
									if len(text) > 0 {
										// 检查是否为数字1-9
										num, err := strconv.Atoi(text)
										if err != nil || num < 1 || num > 9 {
											cells[row][col].SetText("")
											return
										}

										// 尝试设置值
										err = app.GameManager.MakeMove(row, col, num)
										if err != nil {
											cells[row][col].SetText("")
											app.StatusLabel.SetText(fmt.Sprintf("错误：%v", err))
											return
										}

										// 检查游戏是否完成
										if app.GameManager.GetCurrentState() == core.GameStateCompleted {
											// 计算用时
											timeSpent := time.Since(app.StartTime).Seconds()
											// 更新统计信息
											app.GameManager.CompleteGame(int64(math.Round(timeSpent)))

											app.StatusLabel.SetText(fmt.Sprintf("恭喜！你完成了这个%s级别的数独游戏！用时：%s",
												app.CurrentDiff, app.TimerLabel.Text()))

											// 停止计时器
											app.stopTimer()

											// 显示统计信息
											app.showStatistics()
										}
									} else {
										// 清空单元格
										app.GameManager.MakeMove(row, col, 0)
										app.StatusLabel.SetText("继续努力！")
									}
								},
							}

							cellWidgets = append(cellWidgets, le)
						}
					}
					return cellWidgets
				}(),
			},
		},
		AssignTo: &app.MainWindow,
		OnSizeChanged: func() {
			log.Println("主窗口尺寸变化，保存单元格引用")
			// 保存单元格引用
			for row := 0; row < 9; row++ {
				for col := 0; col < 9; col++ {
					app.Cells[row][col] = cells[row][col]
					// 设置字体
					font, _ := walk.NewFont("Arial", 10, 0)
					app.Cells[row][col].SetFont(font)
				}
			}
			// 初始化游戏
			log.Println("初始化游戏...")
			app.InitializeGame()
			log.Println("游戏初始化完成")
		},
	}
	log.Println("调用MainWindow.Run()...")
	exitCode, err := mw.Run()
	if err != nil {
		log.Printf("MainWindow.Run() 失败: %v (退出码: %d)\n", err, exitCode)
		fmt.Printf("主窗口运行失败: %v (退出码: %d)\n", err, exitCode)
	} else {
		log.Printf("MainWindow.Run() 成功返回，退出码: %d\n", exitCode)
		fmt.Printf("主窗口成功退出，退出码: %d\n", exitCode)
	}
	log.Println("程序结束")
	fmt.Println("程序结束")
}
