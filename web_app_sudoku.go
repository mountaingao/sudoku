package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"sudoku/core"
)

// 打开浏览器函数
func openBrowser(url string) {
	var err error

	switch runtime.GOOS {
	case "windows":
		err = exec.Command("cmd", "/c", "start", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	default:
		log.Printf("不支持的操作系统: %s\n", runtime.GOOS)
	}

	if err != nil {
		log.Printf("打开浏览器失败: %v\n", err)
	} else {
		log.Printf("已打开浏览器访问: %s\n", url)
	}
}

// WebAppSudoku Web应用版数独结构体
type WebAppSudoku struct {
	GameManager *core.GameManager
	TimeElapsed int
	ticker      *time.Ticker
	StartTime   time.Time
	IsPlaying   bool
}

// CellUpdate 单元格更新请求
type CellUpdate struct {
	Row   int    `json:"row"`
	Col   int    `json:"col"`
	Value string `json:"value"`
}

// APIResponse API响应结构
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// GameStateResponse 游戏状态响应
type GameStateResponse struct {
	Board      [9][9]int  `json:"board"`
	GivenCells [9][9]bool `json:"givenCells"`
	Status     string     `json:"status"`
	Time       string     `json:"time"`
	Difficulty string     `json:"difficulty"`
}

// HintResponse 提示响应
type HintResponse struct {
	Row         int    `json:"row"`
	Col         int    `json:"col"`
	Value       int    `json:"value"`
	Strategy    string `json:"strategy"`
	Explanation string `json:"explanation"`
}

// NewWebAppSudoku 创建新的Web应用数独实例
func NewWebAppSudoku() *WebAppSudoku {
	return &WebAppSudoku{
		GameManager: core.NewGameManager(),
		TimeElapsed: 0,
		IsPlaying:   false,
	}
}

// StartTimer 启动计时器
func (s *WebAppSudoku) StartTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}

	s.IsPlaying = true
	s.StartTime = time.Now()
	s.ticker = time.NewTicker(time.Second)
	go func() {
		for range s.ticker.C {
			if s.IsPlaying {
				s.TimeElapsed++
			}
		}
	}()
}

// StopTimer 停止计时器
func (s *WebAppSudoku) StopTimer() {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.IsPlaying = false
}

// GetTimeString 获取格式化的时间字符串
func (s *WebAppSudoku) GetTimeString() string {
	minutes := s.TimeElapsed / 60
	seconds := s.TimeElapsed % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// InitializeGame 初始化游戏
func (s *WebAppSudoku) InitializeGame(difficulty string) error {
	s.StopTimer()
	s.TimeElapsed = 0

	// 创建新游戏
	_, err := s.GameManager.StartNewGame(difficulty)
	if err != nil {
		return err
	}

	// 开始计时器
	s.StartTimer()
	return nil
}

// GetGameState 获取游戏状态
func (s *WebAppSudoku) GetGameState() GameStateResponse {
	response := GameStateResponse{
		Time:       s.GetTimeString(),
		Difficulty: s.GameManager.GetDifficulty(),
	}

	// 获取当前游戏
	sudoku := s.GameManager.GetCurrentGame()
	if sudoku != nil {
		// 填充棋盘数据
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				response.Board[row][col] = sudoku.GetCellValue(row, col)
				response.GivenCells[row][col] = sudoku.IsGivenCell(row, col)
			}
		}
	}

	// 设置状态
	state := s.GameManager.GetCurrentState()
	switch state {
	case core.GameStateNotStarted:
		response.Status = "not_started"
	case core.GameStatePlaying:
		response.Status = "playing"
	case core.GameStatePaused:
		response.Status = "paused"
	case core.GameStateCompleted:
		response.Status = "completed"
	case core.GameStateQuit:
		response.Status = "quit"
	default:
		response.Status = "unknown"
	}

	return response
}

// HandleCellUpdate 处理单元格更新
func (s *WebAppSudoku) HandleCellUpdate(update CellUpdate) error {
	if s.GameManager.GetCurrentState() != core.GameStatePlaying {
		return fmt.Errorf("游戏未在进行中")
	}

	// 转换值
	numValue := 0
	if update.Value != "" {
		num, err := strconv.Atoi(update.Value)
		if err != nil || num < 1 || num > 9 {
			return fmt.Errorf("无效的数字输入")
		}
		numValue = num
	}

	// 执行移动
	return s.GameManager.MakeMove(update.Row, update.Col, numValue)
}

// HandleGetHint 处理获取提示请求
func (s *WebAppSudoku) HandleGetHint() (*HintResponse, error) {
	hint, err := s.GameManager.GetHint()
	if err != nil {
		return nil, err
	}

	if hint == nil {
		return nil, fmt.Errorf("无法获取提示")
	}

	// 执行移动
	err = s.GameManager.MakeMove(hint.Row, hint.Col, hint.Value)
	if err != nil {
		return nil, err
	}

	return &HintResponse{
		Row:         hint.Row,
		Col:         hint.Col,
		Value:       hint.Value,
		Strategy:    hint.Strategy,
		Explanation: hint.Explanation,
	}, nil
}

// HandlePauseResume 处理暂停/继续请求
func (s *WebAppSudoku) HandlePauseResume() error {
	if s.GameManager.GetCurrentState() == core.GameStatePlaying {
		s.GameManager.PauseGame()
		s.StopTimer()
	} else if s.GameManager.GetCurrentState() == core.GameStatePaused {
		s.GameManager.ResumeGame()
		s.StartTimer()
	} else {
		return fmt.Errorf("游戏未在进行中")
	}
	return nil
}

// HandleClearBoard 处理清空棋盘请求
func (s *WebAppSudoku) HandleClearBoard() error {
	if s.GameManager.GetCurrentState() != core.GameStatePlaying {
		return fmt.Errorf("游戏未在进行中")
	}

	sudoku := s.GameManager.GetCurrentGame()
	if sudoku == nil {
		return fmt.Errorf("无当前游戏")
	}

	// 清空所有非给定的单元格
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if !sudoku.IsGivenCell(row, col) {
				s.GameManager.MakeMove(row, col, 0)
			}
		}
	}
	return nil
}

// HandleShowAnswer 处理显示答案请求
func (s *WebAppSudoku) HandleShowAnswer() error {
	if s.GameManager.GetCurrentState() != core.GameStatePlaying {
		return fmt.Errorf("游戏未在进行中")
	}

	sudoku := s.GameManager.GetCurrentGame()
	if sudoku == nil {
		return fmt.Errorf("无当前游戏")
	}

	// 显示完整答案
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			s.GameManager.MakeMove(row, col, sudoku.Solution[row][col])
		}
	}

	// 停止游戏
	s.StopTimer()
	s.GameManager.QuitGame()
	return nil
}

// 创建HTML内容
func createHTML() string {
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>数独游戏</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			text-align: center;
			background-color: #f5f5f5;
			margin: 0;
			padding: 20px;
		}
		.container {
			max-width: 1000px;
			margin: 0 auto;
			background-color: white;
			padding: 20px;
			border-radius: 10px;
			box-shadow: 0 0 10px rgba(0,0,0,0.1);
			display: flex;
			flex-direction: column;
			align-items: center;
		}
		.main-content {
			display: flex;
			gap: 30px;
			align-items: flex-start;
			width: 100%;
			justify-content: center;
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
			font-size: 14px;
		}
		.controls button:hover {
			background-color: #45a049;
		}
		.controls select {
			padding: 8px;
			margin: 5px;
			font-size: 14px;
		}
		.sudoku-board {
			display: inline-grid;
			grid-template-columns: repeat(9, 45px);
			grid-template-rows: repeat(9, 45px);
			gap: 1px;
			background-color: #333;
			padding: 3px;
			margin: 20px auto;
		}
		.sudoku-cell {
			width: 45px;
			height: 45px;
			text-align: center;
			font-size: 18px;
			border: 1px solid #ddd;
			font-family: Arial, sans-serif;
			background-color: #e6f3ff; /* 默认淡蓝色背景 */
		}
		.sudoku-cell:focus {
			outline: 2px solid #4CAF50;
			z-index: 1;
			background-color: #ffffcc !important;
		}
		/* 九宫格背景色：蓝紫色交替模式 */
		/* 第一行（上排）区块：蓝、紫、蓝 */
		/* 左上区块：蓝色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 1),
		.sudoku-board .sudoku-cell:nth-child(81n + 2),
		.sudoku-board .sudoku-cell:nth-child(81n + 3),
		.sudoku-board .sudoku-cell:nth-child(81n + 10),
		.sudoku-board .sudoku-cell:nth-child(81n + 11),
		.sudoku-board .sudoku-cell:nth-child(81n + 12),
		.sudoku-board .sudoku-cell:nth-child(81n + 19),
		.sudoku-board .sudoku-cell:nth-child(81n + 20),
		.sudoku-board .sudoku-cell:nth-child(81n + 21) {
			background-color: #e6f3ff; /* 淡蓝色 */
		}
		/* 中上区块：紫色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 4),
		.sudoku-board .sudoku-cell:nth-child(81n + 5),
		.sudoku-board .sudoku-cell:nth-child(81n + 6),
		.sudoku-board .sudoku-cell:nth-child(81n + 13),
		.sudoku-board .sudoku-cell:nth-child(81n + 14),
		.sudoku-board .sudoku-cell:nth-child(81n + 15),
		.sudoku-board .sudoku-cell:nth-child(81n + 22),
		.sudoku-board .sudoku-cell:nth-child(81n + 23),
		.sudoku-board .sudoku-cell:nth-child(81n + 24) {
			background-color: #f0e6ff; /* 淡紫色 */
		}
		/* 右上区块：蓝色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 7),
		.sudoku-board .sudoku-cell:nth-child(81n + 8),
		.sudoku-board .sudoku-cell:nth-child(81n + 9),
		.sudoku-board .sudoku-cell:nth-child(81n + 16),
		.sudoku-board .sudoku-cell:nth-child(81n + 17),
		.sudoku-board .sudoku-cell:nth-child(81n + 18),
		.sudoku-board .sudoku-cell:nth-child(81n + 25),
		.sudoku-board .sudoku-cell:nth-child(81n + 26),
		.sudoku-board .sudoku-cell:nth-child(81n + 27) {
			background-color: #e6f3ff; /* 淡蓝色 */
		}
		
		/* 第二行（中排）区块：紫、蓝、紫 */
		/* 左中区块：紫色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 28),
		.sudoku-board .sudoku-cell:nth-child(81n + 29),
		.sudoku-board .sudoku-cell:nth-child(81n + 30),
		.sudoku-board .sudoku-cell:nth-child(81n + 37),
		.sudoku-board .sudoku-cell:nth-child(81n + 38),
		.sudoku-board .sudoku-cell:nth-child(81n + 39),
		.sudoku-board .sudoku-cell:nth-child(81n + 46),
		.sudoku-board .sudoku-cell:nth-child(81n + 47),
		.sudoku-board .sudoku-cell:nth-child(81n + 48) {
			background-color: #f0e6ff; /* 淡紫色 */
		}
		/* 中中区块：蓝色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 31),
		.sudoku-board .sudoku-cell:nth-child(81n + 32),
		.sudoku-board .sudoku-cell:nth-child(81n + 33),
		.sudoku-board .sudoku-cell:nth-child(81n + 40),
		.sudoku-board .sudoku-cell:nth-child(81n + 41),
		.sudoku-board .sudoku-cell:nth-child(81n + 42),
		.sudoku-board .sudoku-cell:nth-child(81n + 49),
		.sudoku-board .sudoku-cell:nth-child(81n + 50),
		.sudoku-board .sudoku-cell:nth-child(81n + 51) {
			background-color: #e6f3ff; /* 淡蓝色 */
		}
		/* 右中区块：紫色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 34),
		.sudoku-board .sudoku-cell:nth-child(81n + 35),
		.sudoku-board .sudoku-cell:nth-child(81n + 36),
		.sudoku-board .sudoku-cell:nth-child(81n + 43),
		.sudoku-board .sudoku-cell:nth-child(81n + 44),
		.sudoku-board .sudoku-cell:nth-child(81n + 45),
		.sudoku-board .sudoku-cell:nth-child(81n + 52),
		.sudoku-board .sudoku-cell:nth-child(81n + 53),
		.sudoku-board .sudoku-cell:nth-child(81n + 54) {
			background-color: #f0e6ff; /* 淡紫色 */
		}
		
		/* 第三行（下排）区块：蓝、紫、蓝 */
		/* 左下区块：蓝色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 55),
		.sudoku-board .sudoku-cell:nth-child(81n + 56),
		.sudoku-board .sudoku-cell:nth-child(81n + 57),
		.sudoku-board .sudoku-cell:nth-child(81n + 64),
		.sudoku-board .sudoku-cell:nth-child(81n + 65),
		.sudoku-board .sudoku-cell:nth-child(81n + 66),
		.sudoku-board .sudoku-cell:nth-child(81n + 73),
		.sudoku-board .sudoku-cell:nth-child(81n + 74),
		.sudoku-board .sudoku-cell:nth-child(81n + 75) {
			background-color: #e6f3ff; /* 淡蓝色 */
		}
		/* 中下区块：紫色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 58),
		.sudoku-board .sudoku-cell:nth-child(81n + 59),
		.sudoku-board .sudoku-cell:nth-child(81n + 60),
		.sudoku-board .sudoku-cell:nth-child(81n + 67),
		.sudoku-board .sudoku-cell:nth-child(81n + 68),
		.sudoku-board .sudoku-cell:nth-child(81n + 69),
		.sudoku-board .sudoku-cell:nth-child(81n + 76),
		.sudoku-board .sudoku-cell:nth-child(81n + 77),
		.sudoku-board .sudoku-cell:nth-child(81n + 78) {
			background-color: #f0e6ff; /* 淡紫色 */
		}
		/* 右下区块：蓝色 */
		.sudoku-board .sudoku-cell:nth-child(81n + 61),
		.sudoku-board .sudoku-cell:nth-child(81n + 62),
		.sudoku-board .sudoku-cell:nth-child(81n + 63),
		.sudoku-board .sudoku-cell:nth-child(81n + 70),
		.sudoku-board .sudoku-cell:nth-child(81n + 71),
		.sudoku-board .sudoku-cell:nth-child(81n + 72),
		.sudoku-board .sudoku-cell:nth-child(81n + 79),
		.sudoku-board .sudoku-cell:nth-child(81n + 80),
		.sudoku-board .sudoku-cell:nth-child(81n + 81) {
			background-color: #e6f3ff; /* 淡蓝色 */
		}
		.sudoku-cell.given {
			font-weight: bold;
			color: #333;
			opacity: 0.9;
		}
		.sudoku-cell.user {
			color: #0066cc;
		}
		.sudoku-cell.hint {
			color: #009933;
			font-weight: bold;
		}
		/* 高亮样式 */
		.sudoku-cell.highlight-row,
		.sudoku-cell.highlight-col,
		.sudoku-cell.highlight-box {
			background-color: #d4f7d4 !important;
		}
		/* 3x3 区块边框 */
		.sudoku-cell:nth-child(3n) {
			border-right: 2px solid #333;
		}
		.sudoku-cell:nth-child(n+19):nth-child(-n+27),
		.sudoku-cell:nth-child(n+46):nth-child(-n+54) {
			border-bottom: 2px solid #333;
		}
		/* 数字统计样式 */
		.number-stats {
			background-color: #f9f9f9;
			padding: 15px;
			border-radius: 8px;
			border: 1px solid #ddd;
			width: 200px;
		}
		.number-stats h3 {
			margin-top: 0;
			color: #333;
		}
		.stat-item {
			display: flex;
			justify-content: space-between;
			align-items: center;
			padding: 5px 0;
			border-bottom: 1px solid #eee;
		}
		.stat-item:last-child {
			border-bottom: none;
		}
		.stat-number {
			font-weight: bold;
			font-size: 18px;
			width: 20px;
		}
		.stat-count {
			background-color: #4CAF50;
			color: white;
			padding: 2px 8px;
			border-radius: 12px;
			font-size: 14px;
			min-width: 20px;
		}
		/* 学习模式开关 */
		.learning-mode-toggle {
			margin: 15px 0;
		}
		.toggle-switch {
			position: relative;
			display: inline-block;
			width: 60px;
			height: 34px;
		}
		.toggle-switch input {
			opacity: 0;
			width: 0;
			height: 0;
		}
		.toggle-slider {
			position: absolute;
			cursor: pointer;
			top: 0;
			left: 0;
			right: 0;
			top: 0;
			top: 0;
			height: 34px;
			background-color: #ccc;
			transition: .4s;
			border-radius: 34px;
		}
		.toggle-slider:before {
			position: absolute;
			content: "";
			height: 26px;
			width: 26px;
			left: 4px;
			top: 4px;
			background-color: white;
			transition: .4s;
			border-radius: 50%;
		}
		input:checked + .toggle-slider {
			background-color: #4CAF50;
		}
		input:checked + .toggle-slider:before {
			transform: translateX(26px);
		}
		.status-bar {
			margin-top: 20px;
			font-size: 16px;
			color: #666;
		}
		.modal {
			display: none;
			position: fixed;
			z-index: 1000;
			left: 0;
			top: 0;
			width: 100%;
			height: 100%;
			overflow: auto;
			background-color: rgba(0,0,0,0.5);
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
		.close {
			color: #aaa;
			float: right;
			font-size: 28px;
			font-weight: bold;
		}
		.close:hover,
		.close:focus {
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
				<button id="clear">清空</button>
				<button id="show-answer">查看答案</button>
			</div>
			
			<!-- 学习模式开关 -->
			<div class="learning-mode-toggle">
				<label>学习模式: </label>
				<label class="toggle-switch">
					<input type="checkbox" id="learning-mode">
					<span class="toggle-slider"></span>
				</label>
			</div>
			
			<div class="main-content">
				<div class="sudoku-board" id="sudoku-board">
					<!-- 单元格将通过JavaScript动态创建 -->
				</div>
				
				<div class="number-stats">
					<h3>数字统计</h3>
					<div id="stats-container">
						<!-- 数字统计将通过JavaScript动态创建 -->
					</div>
				</div>
			</div>
		
		<div class="status-bar">
			<span>时间: <span id="timer">00:00</span></span>
			<span style="margin-left: 20px;">难度: <span id="difficulty-display">入门</span></span>
			<span style="margin-left: 20px;">状态: <span id="status">准备就绪</span></span>
		</div>
	</div>
	
	<!-- 提示对话框 -->
	<div id="hint-modal" class="modal">
		<div class="modal-content">
			<span class="close" onclick="closeModal('hint-modal')">&times;</span>
			<h2>提示</h2>
			<p><strong>策略:</strong> <span id="hint-strategy"></span></p>
			<p><strong>解释:</strong> <span id="hint-explanation"></span></p>
		</div>
	</div>
	
	<!-- 确认对话框 -->
	<div id="confirm-modal" class="modal">
		<div class="modal-content">
			<span class="close" onclick="closeModal('confirm-modal')">&times;</span>
			<h2>确认操作</h2>
			<p id="confirm-message">确定要执行此操作吗？</p>
			<button onclick="confirmAction()">确定</button>
			<button onclick="closeModal('confirm-modal')">取消</button>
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
					cell.id = 'cell-'+row+'-'+col;
					cell.maxLength = 1;
					cell.dataset.row = row;
					cell.dataset.col = col;
					
					// 只允许输入1-9
					cell.oninput = function(e) {
						this.value = this.value.replace(/[^1-9]/g, '');
						if (this.value || this.value === '') {
							updateCell(this.dataset.row, this.dataset.col, this.value);
						}
					};
					
					board.appendChild(cell);
				}
			}
		}
		
		// 更新单元格
		function updateCell(row, col, value) {
			fetch('/api/cell-update', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({ row: parseInt(row), col: parseInt(col), value: value })
			})
			.then(response => response.json())
			.then(data => {
					if (!data.success) {
						// 如果失败，清除输入
						document.getElementById('cell-'+row+'-'+col).value = '';
						updateStatus(data.message || '操作失败');
					}
				// 重新加载游戏状态以更新UI
				loadGameState();
			})
			.catch(error => {
				console.error('更新单元格失败:', error);
				updateStatus('网络错误');
			});
		}
		
		// 开始新游戏
		function startNewGame() {
			const difficulty = document.getElementById('difficulty').value;
			fetch('/api/new-game', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({ difficulty: difficulty })
			})
			.then(response => response.json())
			.then(data => {
				if (data.success) {
					loadGameState();
					// 更新难度显示
					updateDifficultyDisplay(difficulty);
				} else {
					updateStatus(data.message || '创建游戏失败');
				}
			})
			.catch(error => {
				console.error('开始新游戏失败:', error);
				updateStatus('网络错误');
			});
		}
		
		// 获取提示
		function getHint() {
			fetch('/api/get-hint')
			.then(response => response.json())
			.then(data => {
				if (data.success && data.data) {
					// 显示提示信息
					document.getElementById('hint-strategy').textContent = data.data.strategy;
					document.getElementById('hint-explanation').textContent = data.data.explanation;
					openModal('hint-modal');
					// 重新加载游戏状态以更新UI
					loadGameState();
				} else {
					updateStatus(data.message || '获取提示失败');
				}
			})
			.catch(error => {
				console.error('获取提示失败:', error);
				updateStatus('网络错误');
			});
		}
		
		// 暂停/继续游戏
		function pauseResumeGame() {
			fetch('/api/pause-resume')
			.then(response => response.json())
			.then(data => {
				if (data.success) {
					loadGameState();
				} else {
					updateStatus(data.message || '操作失败');
				}
			})
			.catch(error => {
				console.error('暂停/继续失败:', error);
				updateStatus('网络错误');
			});
		}
		
		// 清空棋盘
		function clearBoard() {
			fetch('/api/clear-board')
			.then(response => response.json())
			.then(data => {
				if (data.success) {
					loadGameState();
				} else {
					updateStatus(data.message || '清空棋盘失败');
				}
			})
			.catch(error => {
				console.error('清空棋盘失败:', error);
				updateStatus('网络错误');
			});
		}
		
		// 显示答案
		function showAnswer() {
			fetch('/api/show-answer')
			.then(response => response.json())
			.then(data => {
				if (data.success) {
					loadGameState();
				} else {
					updateStatus(data.message || '显示答案失败');
				}
			})
			.catch(error => {
				console.error('显示答案失败:', error);
				updateStatus('网络错误');
			});
		}
		
		// 记录当前高亮的单元格
		let highlightedCell = null;
		
		// 加载游戏状态
		function loadGameState() {
			fetch('/api/game-state')
			.then(response => response.json())
			.then(data => {
				if (data.success && data.data) {
					const gameState = data.data;
					
					// 保存当前高亮的单元格信息
					const learningModeEnabled = document.getElementById('learning-mode').checked;
					const currentHighlighted = highlightedCell;
					
					// 更新棋盘
		for (let row = 0; row < 9; row++) {
			for (let col = 0; col < 9; col++) {
				const cell = document.getElementById('cell-'+row+'-'+col);
				const value = gameState.board[row][col];
				const isGiven = gameState.givenCells[row][col];
				
				cell.value = value ? value : '';
				cell.className = 'sudoku-cell';
				cell.readOnly = isGiven;
				
				if (isGiven) {
					cell.classList.add('given');
				} else if (value) {
					cell.classList.add('user');
				}
			}
		}
		
		// 如果学习模式开启且有高亮的单元格，恢复高亮状态
		if (learningModeEnabled && currentHighlighted) {
			highlightCell(currentHighlighted.row, currentHighlighted.col);
		}
		
		// 更新数字统计
		updateNumberStats(gameState.board);
					
					// 更新状态信息
					document.getElementById('timer').textContent = gameState.time;
					updateStatus(getStatusText(gameState.status));
					updateDifficultyDisplay(gameState.difficulty);
				}
			})
			.catch(error => {
				console.error('加载游戏状态失败:', error);
			});
		}
		
		// 更新状态显示
		function updateStatus(statusText) {
			document.getElementById('status').textContent = statusText;
		}
		
		// 更新难度显示
		function updateDifficultyDisplay(difficulty) {
			let displayText = '入门';
			switch(difficulty) {
				case 'medium': displayText = '中级'; break;
				case 'hard': displayText = '高级'; break;
				case 'expert': displayText = '专家'; break;
			}
			document.getElementById('difficulty-display').textContent = displayText;
		}
		
		// 获取状态文本
		function getStatusText(status) {
			switch(status) {
				case 'not_started': return '准备就绪';
				case 'playing': return '游戏进行中';
				case 'paused': return '游戏已暂停';
				case 'completed': return '恭喜！完成数独！';
				case 'quit': return '游戏已结束';
				default: return '未知状态';
			}
		}
		
		// 打开对话框
		function openModal(modalId) {
			document.getElementById(modalId).style.display = 'block';
		}
		
		// 关闭对话框
		function closeModal(modalId) {
			document.getElementById(modalId).style.display = 'none';
		}
		
		// 确认回调
		let confirmCallback = null;
		function showConfirm(message, callback) {
			document.getElementById('confirm-message').textContent = message;
			confirmCallback = callback;
			openModal('confirm-modal');
		}
		
		// 确认操作
		function confirmAction() {
			if (confirmCallback) {
				confirmCallback();
			}
			closeModal('confirm-modal');
		}
		
		// 注册事件监听器
		document.getElementById('new-game').addEventListener('click', function() {
			// 检查当前游戏状态
			const statusText = document.getElementById('status').textContent;
			if (statusText === '游戏进行中') {
				showConfirm('当前游戏尚未完成，确定要开始新游戏吗？', startNewGame);
			} else {
				startNewGame();
			}
		});
		
		document.getElementById('hint').addEventListener('click', getHint);
		document.getElementById('pause-resume').addEventListener('click', pauseResumeGame);
		document.getElementById('clear').addEventListener('click', clearBoard);
		document.getElementById('show-answer').addEventListener('click', function() {
			showConfirm('确定要查看答案吗？这将结束当前游戏。', showAnswer);
		});
		
		// 初始化
		createSudokuBoard();
		createNumberStats();
		loadGameState();
		
		// 定时更新游戏状态
		setInterval(loadGameState, 1000);
		
		// 学习模式相关功能
		function createNumberStats() {
			const container = document.getElementById('stats-container');
			container.innerHTML = '';
			
			for (let i = 1; i <= 9; i++) {
				const statItem = document.createElement('div');
				statItem.className = 'stat-item';
				statItem.id = 'stat-' + i;
				
				const numberSpan = document.createElement('span');
				numberSpan.className = 'stat-number';
				numberSpan.textContent = i;
				
				const countSpan = document.createElement('span');
				countSpan.className = 'stat-count';
				countSpan.textContent = '0';
				
				statItem.appendChild(numberSpan);
				statItem.appendChild(countSpan);
				container.appendChild(statItem);
			}
		}
		
		function updateNumberStats(board) {
			// 计算每个数字出现的次数
			const counts = {};
			for (let i = 1; i <= 9; i++) {
				counts[i] = 0;
			}
			
			for (let row = 0; row < 9; row++) {
				for (let col = 0; col < 9; col++) {
					const value = board[row][col];
					if (value >= 1 && value <= 9) {
						counts[value]++;
					}
				}
			}
			
			// 更新统计显示
			for (let i = 1; i <= 9; i++) {
				const statElem = document.getElementById('stat-' + i);
				if (statElem) {
					const countSpan = statElem.querySelector('.stat-count');
					countSpan.textContent = counts[i];
					
					// 如果已经填了9个，标记为完成（绿色深一点）
					if (counts[i] === 9) {
						countSpan.style.backgroundColor = '#2E7D32';
						countSpan.style.fontWeight = 'bold';
					} else {
						countSpan.style.backgroundColor = '#4CAF50';
						countSpan.style.fontWeight = 'normal';
					}
				}
			}
		}
		
		function highlightCell(row, col) {
			// 记录当前高亮的单元格
			highlightedCell = {row, col};
			
			// 清除所有高亮
			clearHighlights();
			
			// 高亮当前行
			for (let c = 0; c < 9; c++) {
				const cell = document.getElementById('cell-' + row + '-' + c);
				if (cell) {
					cell.classList.add('highlight-row');
				}
			}
			
			// 高亮当前列
			for (let r = 0; r < 9; r++) {
				const cell = document.getElementById('cell-' + r + '-' + col);
				if (cell) {
					cell.classList.add('highlight-col');
				}
			}
			
			// 高亮当前九宫格
			const boxRow = Math.floor(row / 3) * 3;
			const boxCol = Math.floor(col / 3) * 3;
			for (let r = 0; r < 3; r++) {
				for (let c = 0; c < 3; c++) {
					const cell = document.getElementById('cell-' + (boxRow + r) + '-' + (boxCol + c));
					if (cell) {
						cell.classList.add('highlight-box');
					}
				}
			}
		}
		
		function clearHighlights() {
			const cells = document.querySelectorAll('.sudoku-cell');
			cells.forEach(cell => {
				cell.classList.remove('highlight-row', 'highlight-col', 'highlight-box');
			});
		}
		
		// 为所有单元格添加点击事件处理
		document.getElementById('sudoku-board').addEventListener('click', function(event) {
			if (event.target.classList.contains('sudoku-cell')) {
				if (document.getElementById('learning-mode').checked) {
					const row = parseInt(event.target.dataset.row);
					const col = parseInt(event.target.dataset.col);
					highlightCell(row, col);
				}
			}
			// 不再在点击非单元格区域时清除高亮，让高亮状态保持直到点击下一个单元格或关闭学习模式
		});
		
		// 当学习模式关闭时清除所有高亮
		document.getElementById('learning-mode').addEventListener('change', function() {
			if (!this.checked) {
				clearHighlights();
				highlightedCell = null;
			} else if (highlightedCell) {
				// 如果重新打开学习模式且有之前高亮的单元格，则恢复高亮
				highlightCell(highlightedCell.row, highlightedCell.col);
			}
		});
		
		// 添加键盘控制功能
		document.addEventListener('keydown', function(event) {
			// 如果没有活动元素或者活动元素不是数独单元格，则不处理
			const activeElement = document.activeElement;
			if (!activeElement || !activeElement.classList.contains('sudoku-cell')) {
				// 如果按下的是数字键，尝试聚焦到第一个可用的单元格
				if (event.key >= '1' && event.key <= '9') {
					for (let row = 0; row < 9; row++) {
						for (let col = 0; col < 9; col++) {
							const cell = document.getElementById('cell-'+row+'-'+col);
							if (!cell.readOnly) {
								cell.focus();
								return;
							}
						}
					}
				}
				return;
			}
			
			const currentRow = parseInt(activeElement.dataset.row);
			const currentCol = parseInt(activeElement.dataset.col);
			let newRow = currentRow;
			let newCol = currentCol;
			
			// 处理方向键
			switch(event.key) {
				case 'ArrowUp':
					newRow = Math.max(0, currentRow - 1);
					event.preventDefault();
					break;
				case 'ArrowDown':
					newRow = Math.min(8, currentRow + 1);
					event.preventDefault();
					break;
				case 'ArrowLeft':
					newCol = Math.max(0, currentCol - 1);
					event.preventDefault();
					break;
				case 'ArrowRight':
					newCol = Math.min(8, currentCol + 1);
					event.preventDefault();
					break;
				// 允许使用Delete或Backspace键清空单元格
				case 'Delete':
				case 'Backspace':
					activeElement.value = '';
					updateCell(currentRow, currentCol, '');
					event.preventDefault();
					return;
				default:
					// 其他键不处理
					return;
			}
			
			// 移动焦点到新单元格
			const newCell = document.getElementById('cell-'+newRow+'-'+newCol);
			if (newCell) {
				newCell.focus();
			}
		});
		
		// 点击棋盘时自动聚焦到点击的单元格
		document.getElementById('sudoku-board').addEventListener('click', function(event) {
			if (event.target.classList.contains('sudoku-cell')) {
				event.target.focus();
			}
		});
	</script>
</body>
</html>`
	return html
}

func main() {
	// 设置日志
	logPath := filepath.Join(os.Getenv("TEMP"), "web_app_sudoku.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Println("程序启动中...")
	}

	// 创建应用实例
	app := NewWebAppSudoku()

	// 初始化一个默认游戏
	err = app.InitializeGame(core.Easy)
	if err != nil {
		log.Printf("初始化游戏失败: %v\n", err)
	}

	// 定义API处理函数

	// 获取游戏状态
	http.HandleFunc("/api/game-state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		gameState := app.GetGameState()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Data:    gameState,
		})
	})

	// 更新单元格
	http.HandleFunc("/api/cell-update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		var update CellUpdate
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "无效的请求数据",
			})
			return
		}

		err := app.HandleCellUpdate(update)
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}

		// 检查游戏是否完成
		if app.GameManager.GetCurrentState() == core.GameStateCompleted {
			app.GameManager.CompleteGame(0)
			app.StopTimer()
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{Success: true})
	})

	// 开始新游戏
	http.HandleFunc("/api/new-game", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		var request struct {
			Difficulty string `json:"difficulty"`
		}

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "无效的请求数据",
			})
			return
		}

		err := app.InitializeGame(request.Difficulty)
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{Success: true})
	})

	// 获取提示
	http.HandleFunc("/api/get-hint", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		hint, err := app.HandleGetHint()
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}

		// 检查游戏是否完成
		if app.GameManager.GetCurrentState() == core.GameStateCompleted {
			app.GameManager.CompleteGame(0)
			app.StopTimer()
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Data:    hint,
		})
	})

	// 暂停/继续游戏
	http.HandleFunc("/api/pause-resume", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		err := app.HandlePauseResume()
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{Success: true})
	})

	// 清空棋盘
	http.HandleFunc("/api/clear-board", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		err := app.HandleClearBoard()
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{Success: true})
	})

	// 显示答案
	http.HandleFunc("/api/show-answer", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "方法不允许",
			})
			return
		}

		err := app.HandleShowAnswer()
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(APIResponse{Success: true})
	})

	// 提供HTML页面
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(createHTML()))
	})

	// 添加CORS支持
	http.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// 继续处理其他请求
		switch r.URL.Path {
		case "/api/game-state":
			http.DefaultServeMux.ServeHTTP(w, r)
		case "/api/cell-update":
			http.DefaultServeMux.ServeHTTP(w, r)
		case "/api/new-game":
			http.DefaultServeMux.ServeHTTP(w, r)
		case "/api/get-hint":
			http.DefaultServeMux.ServeHTTP(w, r)
		case "/api/pause-resume":
			http.DefaultServeMux.ServeHTTP(w, r)
		case "/api/clear-board":
			http.DefaultServeMux.ServeHTTP(w, r)
		case "/api/show-answer":
			http.DefaultServeMux.ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(APIResponse{
				Success: false,
				Message: "API不存在",
			})
		}
	})

	// 启动服务器
	serverAddr := ":8080"
	log.Printf("服务器启动在 %s\n", serverAddr)
	log.Println("请在浏览器中访问 http://localhost:8080")

	fmt.Printf("数独游戏Web服务器已启动\n")
	fmt.Printf("请在浏览器中访问 http://localhost:8080\n")
	fmt.Printf("按Ctrl+C停止服务器\n")

	// 启动一个goroutine在后台打开浏览器
	go func() {
		// 给服务器一点时间启动
		time.Sleep(500 * time.Millisecond)
		openBrowser("http://localhost:8080")
	}()

	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatalf("服务器启动失败: %v\n", err)
	}
}
