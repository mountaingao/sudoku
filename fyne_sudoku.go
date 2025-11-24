package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"sudoku/core"
)

// FyneSudokuApp Fyne版数独应用结构体
type FyneSudokuApp struct {
	App         fyne.App
	Window      fyne.Window
	GameManager *core.GameManager
	Cells       [9][9]*widget.Entry
	Difficulty  *widget.Select
	TimerLabel  *widget.Label
	StatusLabel *widget.Label
	TimeElapsed int
	ticker      *time.Ticker
	StartTime   time.Time
}

// NewFyneSudokuApp 创建一个新的Fyne数独应用实例
func NewFyneSudokuApp() *FyneSudokuApp {
	app := app.New()
	window := app.NewWindow("数独游戏")
	window.Resize(fyne.NewSize(600, 700))

	return &FyneSudokuApp{
		App:         app,
		Window:      window,
		GameManager: core.NewGameManager(),
		TimeElapsed: 0,
	}
}

// InitializeGame 初始化游戏
func (s *FyneSudokuApp) InitializeGame(difficulty string) {
	// 停止旧的计时器
	if s.ticker != nil {
		s.ticker.Stop()
	}

	// 创建新的数独游戏
	sudoku, err := s.GameManager.StartNewGame(difficulty)
	if err != nil {
		s.StatusLabel.SetText(fmt.Sprintf("错误：%v", err))
		return
	}

	// 重置计时器
	s.TimeElapsed = 0
	s.StartTime = time.Now()
	s.updateTimer()

	// 更新状态标签
	s.StatusLabel.SetText(fmt.Sprintf("当前难度：%s - 准备就绪", difficulty))

	// 填充数独面板
	s.fillSudokuBoard(sudoku)

	// 启动计时器
	s.startTimer()
}

// fillSudokuBoard 填充数独面板
func (s *FyneSudokuApp) fillSudokuBoard(sudoku *core.Sudoku) {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			value := sudoku.GetCellValue(row, col)
			entry := s.Cells[row][col]

			if value != 0 {
				// 给定的数字
				entry.SetText(fmt.Sprintf("%d", value))
				entry.SetReadOnly(true)
				entry.TextStyle = fyne.TextStyle{Bold: true}
				entry.SetTextColor(fyne.NewColor(0, 0, 0))
			} else {
				// 空白单元格
				entry.SetText("")
				entry.SetReadOnly(false)
				entry.TextStyle = fyne.TextStyle{Bold: false}
				entry.SetTextColor(fyne.NewColor(0, 0, 255))
			}

			// 设置背景色以区分3x3区块
			if (row/3+col/3)%2 == 0 {
				entry.SetBackgroundColor(fyne.NewColor(0.9, 0.9, 0.9))
			} else {
				entry.SetBackgroundColor(fyne.NewColor(1, 1, 1))
			}
		}
	}
}

// startTimer 启动计时器
func (s *FyneSudokuApp) startTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}

	s.ticker = time.NewTicker(time.Second)
	go func() {
		for range s.ticker.C {
			s.TimeElapsed++
			s.Window.Content().Refresh() // 刷新界面
			s.updateTimer()
		}
	}()
}

// updateTimer 更新计时器显示
func (s *FyneSudokuApp) updateTimer() {
	minutes := s.TimeElapsed / 60
	seconds := s.TimeElapsed % 60
	s.TimerLabel.SetText(fmt.Sprintf("%02d:%02d", minutes, seconds))
}

// stopTimer 停止计时器
func (s *FyneSudokuApp) stopTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
}

// CreateUI 创建用户界面
func (s *FyneSudokuApp) CreateUI() {
	// 难度选项
	diffOptions := map[string]string{
		"入门 (Easy)":   core.Easy,
		"中级 (Medium)": core.Medium,
		"高级 (Hard)":   core.Hard,
		"专家 (Expert)": core.Expert,
	}
	options := make([]string, 0, len(diffOptions))
	for option := range diffOptions {
		options = append(options, option)
	}

	s.Difficulty = widget.NewSelect(options, func(value string) {
		// 难度选择变化时不立即开始游戏，等待用户点击"新游戏"按钮
	})
	s.Difficulty.SetSelected(options[0]) // 默认选择入门难度

	// 新游戏按钮
	newGameBtn := widget.NewButton("新游戏", func() {
		diff := diffOptions[s.Difficulty.Selected]
		s.InitializeGame(diff)
	})

	// 提示按钮
	hintBtn := widget.NewButton("提示", func() {
		hint, err := s.GameManager.GetHint()
		if err != nil {
			s.StatusLabel.SetText(fmt.Sprintf("无法获取提示：%v", err))
			return
		}

		if hint != nil {
			// 显示提示
			s.Cells[hint.Row][hint.Col].SetText(fmt.Sprintf("%d", hint.Value))
			s.GameManager.MakeMove(hint.Row, hint.Col, hint.Value)

			// 显示提示信息对话框
			infoWindow := s.App.NewWindow("提示")
			infoWindow.SetContent(container.NewVBox(
				widget.NewLabel(fmt.Sprintf("提示策略: %s", hint.Strategy)),
				widget.NewLabel(""),
				widget.NewLabel(fmt.Sprintf("解释: %s", hint.Explanation)),
				widget.NewButton("确定", func() {
					infoWindow.Close()
				}),
			))
			infoWindow.Resize(fyne.NewSize(400, 300))
			infoWindow.Show()

			// 检查游戏是否完成
			if s.GameManager.GetCurrentState() == core.GameStateCompleted {
				timeSpent := time.Since(s.StartTime).Seconds()
				s.GameManager.CompleteGame(int64(timeSpent))
				s.StatusLabel.SetText("恭喜！你完成了这个数独游戏！")
				s.stopTimer()
			}
		}
	})

	// 暂停/继续按钮
	pauseBtn := widget.NewButton("暂停/继续", func() {
		if s.GameManager.GetCurrentState() == core.GameStatePlaying {
			s.GameManager.PauseGame()
			s.StatusLabel.SetText("游戏已暂停")
			s.stopTimer()
		} else if s.GameManager.GetCurrentState() == core.GameStatePaused {
			s.GameManager.ResumeGame()
			s.StatusLabel.SetText("游戏继续")
			s.startTimer()
		}
	})

	// 清空按钮
	clearBtn := widget.NewButton("清空", func() {
		if s.GameManager.GetCurrentState() != core.GameStatePlaying {
			s.StatusLabel.SetText("游戏未在进行中")
			return
		}

		sudoku := s.GameManager.GetCurrentGame()
		if sudoku == nil {
			return
		}

		// 清空所有非给定的单元格
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				if !sudoku.IsGivenCell(row, col) {
					s.GameManager.MakeMove(row, col, 0)
					s.Cells[row][col].SetText("")
				}
			}
		}
		s.StatusLabel.SetText("已清空所有填入的数字")
	})

	// 查看答案按钮
	showAnswerBtn := widget.NewButton("查看答案", func() {
		if s.GameManager.GetCurrentState() != core.GameStatePlaying {
			s.StatusLabel.SetText("游戏未在进行中")
			return
		}

		sudoku := s.GameManager.GetCurrentGame()
		if sudoku == nil {
			return
		}

		// 显示确认对话框
		confirmWindow := s.App.NewWindow("确认")
		confirmWindow.SetContent(container.NewVBox(
			widget.NewLabel("确定要查看答案吗？这将结束当前游戏。"),
			container.NewGridWithColumns(2,
				widget.NewButton("确定", func() {
					// 显示完整答案
					for row := 0; row < 9; row++ {
						for col := 0; col < 9; col++ {
							value := sudoku.Solution[row][col]
							s.Cells[row][col].SetText(fmt.Sprintf("%d", value))
							s.Cells[row][col].SetTextColor(fyne.NewColor(0, 128, 0))
						}
					}
					s.StatusLabel.SetText("已显示完整答案")
					s.stopTimer()
					s.GameManager.QuitGame()
					confirmWindow.Close()
				}),
				widget.NewButton("取消", func() {
					confirmWindow.Close()
				}),
			),
		))
		confirmWindow.Resize(fyne.NewSize(300, 150))
		confirmWindow.Show()
	})

	// 帮助按钮
	helpBtn := widget.NewButton("帮助", func() {
		helpWindow := s.App.NewWindow("游戏帮助")
		helpContent := widget.NewLabel(`数独游戏规则：

1. 在9x9的网格中填入数字1-9
2. 每行、每列和每个3x3的子网格中不能有重复的数字
3. 游戏有四个难度级别：入门、中级、高级和专家

游戏操作：
- 点击'新游戏'开始一个新的数独游戏
- 点击'提示'获取解题提示
- 点击'暂停/继续'可以暂停或恢复游戏
- 点击'清空'清除所有你填入的数字
- 点击'查看答案'可以查看完整解决方案`)
		helpWindow.SetContent(container.NewScroll(helpContent))
		helpWindow.Resize(fyne.NewSize(400, 400))
		helpWindow.Show()
	})

	// 计时器和状态标签
	s.TimerLabel = widget.NewLabel("00:00")
	s.StatusLabel = widget.NewLabel("准备开始游戏")

	// 创建数独网格
	cellsGrid := container.NewGridWithColumns(9)
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			row, col := row, col // 捕获循环变量
			entry := widget.NewEntry()
			entry.Alignment = fyne.TextAlignCenter
			entry.Resize(fyne.NewSize(50, 50))
			entry.OnChanged = func(text string) {
				if s.GameManager.GetCurrentState() != core.GameStatePlaying {
					return
				}

				if len(text) > 0 {
					// 检查是否为数字1-9
					num, err := strconv.Atoi(text)
					if err != nil || num < 1 || num > 9 {
						entry.SetText("")
						return
					}

					// 尝试设置值
					err = s.GameManager.MakeMove(row, col, num)
					if err != nil {
						entry.SetText("")
						s.StatusLabel.SetText(fmt.Sprintf("错误：%v", err))
						return
					}

					// 检查游戏是否完成
					if s.GameManager.GetCurrentState() == core.GameStateCompleted {
						timeSpent := time.Since(s.StartTime).Seconds()
						s.GameManager.CompleteGame(int64(timeSpent))
						s.StatusLabel.SetText("恭喜！你完成了这个数独游戏！")
						s.stopTimer()
					}
				} else {
					// 清空单元格
					s.GameManager.MakeMove(row, col, 0)
				}
			}

			// 保存单元格引用
			s.Cells[row][col] = entry
			cellsGrid.Add(entry)
		}
	}

	// 创建控制区
	controlRow1 := container.NewHBox(
		widget.NewLabel("难度选择:"),
		s.Difficulty,
		newGameBtn,
		hintBtn,
		pauseBtn,
		layout.NewSpacer(),
	)

	controlRow2 := container.NewHBox(
		clearBtn,
		showAnswerBtn,
		helpBtn,
		layout.NewSpacer(),
	)

	// 创建状态栏
	statusBar := container.NewHBox(
		widget.NewLabel("时间:"),
		s.TimerLabel,
		layout.NewSpacer(),
		s.StatusLabel,
	)

	// 组装主界面
	mainContent := container.NewVBox(
		controlRow1,
		controlRow2,
		statusBar,
		cellsGrid,
	)

	// 设置主窗口内容
	s.Window.SetContent(mainContent)
}

func main() {
	// 设置日志
	logPath := filepath.Join(os.Getenv("TEMP"), "fyne_sudoku.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Println("程序启动中...")
	}

	// 创建并初始化应用
	app := NewFyneSudokuApp()
	app.CreateUI()

	// 启动游戏
	app.InitializeGame(core.Easy)

	// 显示窗口
	app.Window.ShowAndRun()
}
