package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"sudoku/core"
)

// SimpleSudokuApp 简化的数独应用结构体
type SimpleSudokuApp struct {
	MainWindow  *walk.MainWindow
	GameManager *core.GameManager
	Cells       [9][9]*walk.LineEdit
	Difficulty  *walk.ComboBox
	TimerLabel  *walk.Label
	StatusLabel *walk.Label
	TimeElapsed int
	ticker      *time.Ticker
	StartTime   time.Time
}

// NewSimpleSudokuApp 创建一个新的简化数独应用实例
func NewSimpleSudokuApp() *SimpleSudokuApp {
	return &SimpleSudokuApp{
		GameManager: core.NewGameManager(),
		TimeElapsed: 0,
	}
}

// InitializeGame 初始化游戏
func (s *SimpleSudokuApp) InitializeGame(difficulty string) {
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
func (s *SimpleSudokuApp) fillSudokuBoard(sudoku *core.Sudoku) {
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
		}
	}
}

// startTimer 启动计时器
func (s *SimpleSudokuApp) startTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}

	s.ticker = time.NewTicker(time.Second)
	go func() {
		for range s.ticker.C {
			s.TimeElapsed++
			s.MainWindow.Synchronize(func() {
				s.updateTimer()
			})
		}
	}()
}

// updateTimer 更新计时器显示
func (s *SimpleSudokuApp) updateTimer() {
	minutes := s.TimeElapsed / 60
	seconds := s.TimeElapsed % 60
	s.TimerLabel.SetText(fmt.Sprintf("%02d:%02d", minutes, seconds))
}

func main() {
	// 设置日志
	logPath := filepath.Join(os.Getenv("TEMP"), "simple_sudoku.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Println("程序启动中...")
	}

	// 创建应用实例
	app := NewSimpleSudokuApp()

	// 难度选项
	diffOptions := []string{"Easy", "Medium", "Hard", "Expert"}
	diffMap := map[string]string{
		"Easy":   core.Easy,
		"Medium": core.Medium,
		"Hard":   core.Hard,
		"Expert": core.Expert,
	}

	// 创建单元格数组
	cells := [9][9]*walk.LineEdit{}
	cellWidgets := make([]Widget, 0, 81)

	// 构建数独网格
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			row, col := row, col // 捕获循环变量

			// 创建LineEdit控件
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
							if app.ticker != nil {
								app.ticker.Stop()
							}
							app.StatusLabel.SetText("恭喜！你完成了这个数独游戏！")
						}
					} else {
						// 清空单元格
						app.GameManager.MakeMove(row, col, 0)
					}
				},
			}
			cellWidgets = append(cellWidgets, le)
		}
	}

	// 创建主窗口
	mw := MainWindow{
		Title:   "数独游戏",
		MinSize: Size{Width: 600, Height: 700},
		Layout:  VBox{},
		Children: []Widget{
			// 控制区
			Composite{
				Layout: Grid{Columns: 3, Spacing: 10, Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
				Children: []Widget{
					Label{Text: "难度:"},
					ComboBox{
						AssignTo: &app.Difficulty,
						Model:    diffOptions,
						Value:    0,
					},
					PushButton{
						Text: "新游戏",
						OnClicked: func() {
							diff := diffMap[app.Difficulty.Text()]
							app.InitializeGame(diff)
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
					Label{
						AssignTo: &app.StatusLabel,
						Text:     "准备开始游戏",
					},
				},
			},

			// 数独网格
			Composite{
				Layout:   Grid{Columns: 9, Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
				Children: cellWidgets,
			},
		},
		AssignTo: &app.MainWindow,
		OnSizeChanged: func() {
			// 保存单元格引用
			for row := 0; row < 9; row++ {
				for col := 0; col < 9; col++ {
					app.Cells[row][col] = cells[row][col]
				}
			}

			// 初始化游戏
			app.InitializeGame(core.Easy)
		},
	}

	// 运行主窗口
	log.Println("启动主窗口...")
	exitCode, err := mw.Run()
	if err != nil {
		log.Printf("主窗口运行失败: %v (退出码: %d)\n", err, exitCode)
		fmt.Printf("主窗口运行失败: %v\n", err)
	}
}
