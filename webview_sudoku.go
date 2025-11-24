package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/webview/webview2"
	"sudoku/core"
)

// WebSudokuApp WebView版数独应用结构体
type WebSudokuApp struct {
	GameManager *core.GameManager
	TimeElapsed int
	ticker      *time.Ticker
	StartTime   time.Time
	webview     webview2.WebView
}

// CellUpdate 单元格更新消息
type CellUpdate struct {
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Value  string `json:"value"`
	IsGiven bool  `json:"isGiven"`
}

// StatusUpdate 状态更新消息
type StatusUpdate struct {
	Status   string `json:"status"`
	Time     string `json:"time"`
	Difficulty string `json:"difficulty"`
}

// HintMessage 提示消息
type HintMessage struct {
	Row        int    `json:"row"`
	Col        int    `json:"col"`
	Value      int    `json:"value"`
	Strategy   string `json:"strategy"`
	Explanation string `json:"explanation"`
}

// NewWebSudokuApp 创建一个新的WebView数独应用实例
func NewWebSudokuApp() *WebSudokuApp {
	return &WebSudokuApp{
		GameManager: core.NewGameManager(),
		TimeElapsed: 0,
	}
}

// InitializeGame 初始化游戏
func (s *WebSudokuApp) InitializeGame(difficulty string) {
	// 停止旧的计时器
	if s.ticker != nil {
		s.ticker.Stop()
	}

	// 创建新的数独游戏
	sudoku, err := s.GameManager.StartNewGame(difficulty)
	if err != nil {
		s.updateStatus(fmt.Sprintf("错误：%v", err), difficulty)
		return
	}

	// 重置计时器
	s.TimeElapsed = 0
	s.StartTime = time.Now()
	s.updateTimer()

	// 更新状态标签
	s.updateStatus("准备就绪", difficulty)

	// 填充数独面板
	s.fillSudokuBoard(sudoku)

	// 启动计时器
	s.startTimer()
}

// fillSudokuBoard 填充数独面板
func (s *WebSudokuApp) fillSudokuBoard(sudoku *core.Sudoku) {
	// 发送清空所有单元格的命令
	s.webview.Eval("clearBoard()")

	// 逐个发送单元格更新
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			value := sudoku.GetCellValue(row, col)
			isGiven := sudoku.IsGivenCell(row, col)
			valueStr := ""
			if value != 0 {
				valueStr = strconv.Itoa(value)
			}

			// 创建更新消息
			update := CellUpdate{
				Row:    row,
				Col:    col,
				Value:  valueStr,
				IsGiven: isGiven,
			}

			// 转换为JSON
			updateJSON, _ := json.Marshal(update)
			
			// 调用JavaScript函数更新单元格
			s.webview.Eval(fmt.Sprintf("updateCell(%s)", updateJSON))
		}
	}
}

// startTimer 启动计时器
func (s *WebSudokuApp) startTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}

	s.ticker = time.NewTicker(time.Second)
	go func() {
		for range s.ticker.C {
			s.TimeElapsed++
			s.updateTimer()
		}
	}()
}

// updateTimer 更新计时器显示
func (s *WebSudokuApp) updateTimer() {
	minutes := s.TimeElapsed / 60
	seconds := s.TimeElapsed % 60
	timeStr := fmt.Sprintf("%02d:%02d", minutes, seconds)
	
	s.webview.Eval(fmt.Sprintf("updateTime('%s')", timeStr))
}

// updateStatus 更新状态显示
func (s *WebSudokuApp) updateStatus(statusText, difficulty string) {
	update := StatusUpdate{
		Status:     statusText,
		Time:       fmt.Sprintf("%02d:%02d", s.TimeElapsed/60, s.TimeElapsed%60),
		Difficulty: difficulty,
	}
	
	updateJSON, _ := json.Marshal(update)
	s.webview.Eval(fmt.Sprintf("updateStatus(%s)", updateJSON))
}

// stopTimer 停止计时器
func (s *WebSudokuApp) stopTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
}

// createHTML 创建HTML内容
func createHTML() string {
	html := `
<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>数独游戏</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			text-align: center;
			background-color: #f0f0f0;
			margin: 0;
			padding: 20px;
		}
		.container {
			max-width: 800px;
			margin: 0 auto;
			background-color: white;
			padding: 20px;
			border-radius: 10px;
			box-shadow: 0 0 10px rgba(0,0,0,0.1);
		}
		h1 {
			color: #333;
		}
		.controls {
			margin: 20px 0;
		}
		.controls button {
			margin: 5px;
			padding: 8px 15px;
			background-color: #4CAF50;
			color: white;
			border: none;
			border-radius: 4px;
			cursor: pointer;
		}
		.controls button:hover {
			background-color: #45a049;
		}
		.controls select {
			padding: 8px;
			margin: 5px;
		}
		.sudoku-board {
			display: inline-grid;
			grid-template-columns: repeat(9, 40px);
			grid-template-rows: repeat(9, 40px);
			gap: 1px;
			background-color: #333;
			padding: 3px;
			margin: 20px auto;
		}
		.sudoku-cell {
			width: 40px;
			height: 40px;
			text-align: center;
			font-size: 18px;
			border: 1px solid #ddd;
			background-color: white;
		}
		.sudoku-cell.given {
			font-weight: bold;
			background-color: #f0f0f0;
			color: black;
		}
		.sudoku-cell.user-input {
			color: blue;
		}
		.sudoku-cell.hint {
			color: green;
			font-weight: bold;
		}
		/* 3x3 区块边框 */
		.sudoku-cell:nth-child(3n) {
			border-right: 2px solid #333;
		}
		.sudoku-cell:nth-child(n+19):nth-child(-n+27),
		.sudoku-cell:nth-child(n+46):nth-child(-n+54) {
			border-bottom: 2px solid #333;
		}
		.status-bar {
			margin-top: 20px;
			font-size: 16px;
			color: #666;
		}
		.modal {
			display: none;
			position: fixed;
			z-index: 1;
			left: 0;
			top: 0;
			width: 100%;
			height: 100%;
			overflow: auto;
			background-color: rgba(0,0,0,0.4);
		}
		.modal-content {
			background-color: white;
			margin: 15% auto;
			padding: 20px;
			border: 1px solid #888;
			width: 80%;
			max-width: 500px;
			border-radius: 5px;
		}
		.close-btn {
			color: #aaa;
			float: right;
			font-size: 28px;
			font-weight: bold;
		}
		.close-btn:hover,
		.close-btn:focus {
			color: black;
			text-decoration: none;
			cursor: pointer;
		}
	</style>
</head>
<body>
	<div class="container">
		<h1>数独游戏</h1>
		
		<div class="controls">
			<label for="difficulty">难度选择:</label>
			<select id="difficulty">
				<option value="easy">入门 (Easy)</option>
				<option value="medium">中级 (Medium)</option>
				<option value="hard">高级 (Hard)</option>
				<option value="expert">专家 (Expert)</option>
			</select>
			<button id="new-game">新游戏</button>
			<button id="hint">提示</button>
			<button id="pause-resume">暂停/继续</button>
		</div>
		
		<div class="controls">
			<button id="clear">清空</button>
			<button id="show-answer">查看答案</button>
			<button id="help">帮助</button>
		</div>
		
		<div class="sudoku-board" id="sudoku-board">
			<!-- 单元格将通过JavaScript动态创建 -->
		</div>
		
		<div class="status-bar">
			<span>时间: <span id="timer">00:00</span></span>
			<span style="margin-left: 20px;">当前难度: <span id="current-difficulty">入门</span></span>
			<span style="margin-left: 20px;">状态: <span id="status">准备开始游戏</span></span>
		</div>
	</div>
	
	<!-- 提示对话框 -->
	<div id="hint-modal" class="modal">
		<div class="modal-content">
			<span class="close-btn" onclick="closeHintModal()">&times;</span>
			<h2>提示</h2>
			<p><strong>提示策略:</strong> <span id="hint-strategy"></span></p>
			<p><strong>解释:</strong> <span id="hint-explanation"></span></p>
			<button onclick="closeHintModal()">确定</button>
		</div>
	</div>
	
	<!-- 确认对话框 -->
	<div id="confirm-modal" class="modal">
		<div class="modal-content">
			<span class="close-btn" onclick="closeConfirmModal()">&times;</span>
			<h2>确认</h2>
			<p id="confirm-message">确定要执行此操作吗？</p>
			<button onclick="confirmAction()">确定</button>
			<button onclick="closeConfirmModal()">取消</button>
		</div>
	</div>
	
	<!-- 帮助对话框 -->
	<div id="help-modal" class="modal">
		<div class="modal-content">
			<span class="close-btn" onclick="closeHelpModal()">&times;</span>
			<h2>游戏帮助</h2>
			<div id="help-content">
				<h3>数独游戏规则：</h3>
				<ol>
					<li>在9x9的网格中填入数字1-9</li>
					<li>每行、每列和每个3x3的子网格中不能有重复的数字</li>
					<li>游戏有四个难度级别：入门、中级、高级和专家</li>
				</ol>
				<h3>游戏操作：</h3>
				<ul>
					<li>点击'新游戏'开始一个新的数独游戏</li>
					<li>点击'提示'获取解题提示</li>
					<li>点击'暂停/继续'可以暂停或恢复游戏</li>
					<li>点击'清空'清除所有你填入的数字</li>
					<li>点击'查看答案'可以查看完整解决方案</li>
				</ul>
			</div>
		</div>
	</div>

	<script>
		// 创建数独网格
		function createSudokuBoard() {
			const board = document.getElementById('sudoku-board');
			board.innerHTML = '';
			
			for (let row = 0; row < 9; row++) {
				for (let col = 0; col < 9; col++) {
					const cell = document.createElement('input');
					cell.type = 'text';
					cell.className = 'sudoku-cell';
					cell.id = `cell-${row}-${col}`;
					cell.maxLength = 1;
					cell.oninput = function() {
						// 只允许输入1-9的数字
						this.value = this.value.replace(/[^1-9]/g, '');
						if (this.value) {
							// 发送到Go后端
							window.goCellUpdate(row, col, this.value);
						} else {
							// 清空单元格
							window.goCellUpdate(row, col, '');
						}
					};
					board.appendChild(cell);
				}
			}
		}
		
		// 清空所有单元格
		function clearBoard() {
			for (let row = 0; row < 9; row++) {
				for (let col = 0; col < 9; col++) {
					const cell = document.getElementById(`cell-${row}-${col}`);
					cell.value = '';
					cell.className = 'sudoku-cell';
					cell.readOnly = false;
				}
			}
		}
		
		// 更新单个单元格
		function updateCell(data) {
			const cell = document.getElementById(`cell-${data.row}-${data.col}`);
			cell.value = data.value;
			
			// 设置样式
			cell.className = 'sudoku-cell';
			if (data.isGiven) {
				cell.className += ' given';
				cell.readOnly = true;
			} else {
				cell.className += ' user-input';
				cell.readOnly = false;
			}
		}
		
		// 更新时间
		function updateTime(time) {
			document.getElementById('timer').textContent = time;
		}
		
		// 更新状态
		function updateStatus(data) {
			document.getElementById('status').textContent = data.status;
			document.getElementById('timer').textContent = data.time;
			
			// 更新难度显示
			let difficultyText = '入门';
			switch(data.difficulty) {
				case 'medium': difficultyText = '中级'; break;
				case 'hard': difficultyText = '高级'; break;
				case 'expert': difficultyText = '专家'; break;
			}
			document.getElementById('current-difficulty').textContent = difficultyText;
		}
		
		// 显示提示对话框
		function showHintModal(strategy, explanation) {
			document.getElementById('hint-strategy').textContent = strategy;
			document.getElementById('hint-explanation').textContent = explanation;
			document.getElementById('hint-modal').style.display = 'block';
		}
		
		// 关闭提示对话框
		function closeHintModal() {
			document.getElementById('hint-modal').style.display = 'none';
		}
		
		// 显示确认对话框
		let confirmCallback = null;
		function showConfirmModal(message, callback) {
			document.getElementById('confirm-message').textContent = message;
			confirmCallback = callback;
			document.getElementById('confirm-modal').style.display = 'block';
		}
		
		// 确认操作
		function confirmAction() {
			if (confirmCallback) {
				confirmCallback();
				confirmCallback = null;
			}
			closeConfirmModal();
		}
		
		// 关闭确认对话框
		function closeConfirmModal() {
			document.getElementById('confirm-modal').style.display = 'none';
		}
		
		// 显示帮助对话框
		function showHelpModal() {
			document.getElementById('help-modal').style.display = 'block';
		}
		
		// 关闭帮助对话框
		function closeHelpModal() {
			document.getElementById('help-modal').style.display = 'none';
		}
		
		// 注册按钮事件
		document.getElementById('new-game').onclick = function() {
			const difficulty = document.getElementById('difficulty').value;
			// 检查是否需要确认
			if (window.goCheckGameState() === 'playing') {
				showConfirmModal('当前游戏尚未完成，确定要开始新游戏吗？', function() {
					window.goNewGame(difficulty);
				});
			} else {
				window.goNewGame(difficulty);
			}
		};
		
		document.getElementById('hint').onclick = function() {
			window.goGetHint();
		};
		
		document.getElementById('pause-resume').onclick = function() {
			window.goPauseResume();
		};
		
		document.getElementById('clear').onclick = function() {
			window.goClearBoard();
		};
		
		document.getElementById('show-answer').onclick = function() {
			showConfirmModal('确定要查看答案吗？这将结束当前游戏。', function() {
				window.goShowAnswer();
			});
		};
		
		document.getElementById('help').onclick = function() {
			showHelpModal();
		};
		
		// 初始化
		createSudokuBoard();
	</script>
</body>
</html>
	`
	return html
}

func main() {
	// 设置日志
	logPath := filepath.Join(os.Getenv("TEMP"), "webview_sudoku.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Println("程序启动中...")
	}

	// 创建应用
	app := NewWebSudokuApp()

	// 创建WebView
	debug := false
	w := webview2.New(debug)
	defer w.Destroy()

	app.webview = w
	w.SetTitle("数独游戏")
	w.SetSize(800, 700)

	// 设置HTML内容
	html := createHTML()
	w.SetHTML(html)

	// 注册JavaScript到Go的桥接函数
	w.Bind("goCellUpdate", func(row, col int, value string) {
		log.Printf("单元格更新: %d,%d = %s\n", row, col, value)
		
		if app.GameManager.GetCurrentState() != core.GameStatePlaying {
			return
		}

		// 转换值
		numValue := 0
		if value != "" {
			num, err := strconv.Atoi(value)
			if err != nil || num < 1 || num > 9 {
				return
			}
			numValue = num
		}

		// 执行移动
		err := app.GameManager.MakeMove(row, col, numValue)
		if err != nil {
			log.Printf("移动无效: %v\n", err)
			// 更新UI显示错误
			app.updateStatus(fmt.Sprintf("错误：%v", err), app.GameManager.GetDifficulty())
			
			// 清除无效输入
			update := CellUpdate{
				Row:    row,
				Col:    col,
				Value:  "",
				IsGiven: false,
			}
			updateJSON, _ := json.Marshal(update)
			w.Eval(fmt.Sprintf("updateCell(%s)", updateJSON))
			return
		}

		// 检查游戏是否完成
		if app.GameManager.GetCurrentState() == core.GameStateCompleted {
			timeSpent := time.Since(app.StartTime).Seconds()
			app.GameManager.CompleteGame(int64(timeSpent))
			app.updateStatus("恭喜！你完成了这个数独游戏！", app.GameManager.GetDifficulty())
			app.stopTimer()
		}
	})

	w.Bind("goNewGame", func(difficulty string) {
		log.Printf("开始新游戏，难度: %s\n", difficulty)
		app.InitializeGame(difficulty)
	})

	w.Bind("goGetHint", func() {
		log.Println("获取提示")
		hint, err := app.GameManager.GetHint()
		if err != nil {
			app.updateStatus(fmt.Sprintf("无法获取提示：%v", err), app.GameManager.GetDifficulty())
			return
		}

		if hint != nil {
			// 显示提示
			update := CellUpdate{
				Row:    hint.Row,
				Col:    hint.Col,
				Value:  strconv.Itoa(hint.Value),
				IsGiven: false,
			}
			updateJSON, _ := json.Marshal(update)
			w.Eval(fmt.Sprintf("updateCell(%s)", updateJSON))
			
			// 执行移动
			app.GameManager.MakeMove(hint.Row, hint.Col, hint.Value)

			// 显示提示信息
			w.Eval(fmt.Sprintf("showHintModal('%s', '%s')", hint.Strategy, hint.Explanation))

			// 检查游戏是否完成
			if app.GameManager.GetCurrentState() == core.GameStateCompleted {
				timeSpent := time.Since(app.StartTime).Seconds()
				app.GameManager.CompleteGame(int64(timeSpent))
				app.updateStatus("恭喜！你完成了这个数独游戏！", app.GameManager.GetDifficulty())
				app.stopTimer()
			}
		}
	})

	w.Bind("goPauseResume", func() {
		log.Println("暂停/继续游戏")
		if app.GameManager.GetCurrentState() == core.GameStatePlaying {
			app.GameManager.PauseGame()
			app.updateStatus("游戏已暂停", app.GameManager.GetDifficulty())
			app.stopTimer()
		} else if app.GameManager.GetCurrentState() == core.GameStatePaused {
			app.GameManager.ResumeGame()
			app.updateStatus("游戏继续", app.GameManager.GetDifficulty())
			app.startTimer()
		}
	})

	w.Bind("goClearBoard", func() {
		log.Println("清空棋盘")
		if app.GameManager.GetCurrentState() != core.GameStatePlaying {
			app.updateStatus("游戏未在进行中", app.GameManager.GetDifficulty())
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
					update := CellUpdate{
						Row:    row,
						Col:    col,
						Value:  "",
						IsGiven: false,
					}
					updateJSON, _ := json.Marshal(update)
					w.Eval(fmt.Sprintf("updateCell(%s)", updateJSON))
				}
			}
		}
		app.updateStatus("已清空所有填入的数字", app.GameManager.GetDifficulty())
	})

	w.Bind("goShowAnswer", func() {
		log.Println("显示答案")
		if app.GameManager.GetCurrentState() != core.GameStatePlaying {
			app.updateStatus("游戏未在进行中", app.GameManager.GetDifficulty())
			return
		}

		sudoku := app.GameManager.GetCurrentGame()
		if sudoku == nil {
			return
		}

		// 显示完整答案
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				value := sudoku.Solution[row][col]
				update := CellUpdate{
					Row:    row,
					Col:    col,
					Value:  strconv.Itoa(value),
					IsGiven: false,
				}
				updateJSON, _ := json.Marshal(update)
				w.Eval(fmt.Sprintf("updateCell(%s)", updateJSON))
			}
		}
		app.updateStatus("已显示完整答案", app.GameManager.GetDifficulty())
		app.stopTimer()
		app.GameManager.QuitGame()
	})

	w.Bind("goCheckGameState", func() string {
		state := app.GameManager.GetCurrentState()
		if state == core.GameStatePlaying {
			return "playing"
		}
		return "not_playing"
	})

	// 初始化游戏
	app.InitializeGame(core.Easy)

	// 运行WebView
	w.Run()
}