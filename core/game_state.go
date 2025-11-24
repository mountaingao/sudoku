package core

import (
	"errors"
)

// GameState 游戏状态枚举
type GameState int

const (
	GameStateNotStarted GameState = iota // 游戏未开始
	GameStatePlaying                     // 游戏进行中
	GameStatePaused                      // 游戏暂停
	GameStateCompleted                   // 游戏完成
	GameStateQuit                        // 游戏退出
)

// GameManager 游戏管理器
type GameManager struct {
	CurrentGame *Sudoku         // 当前游戏实例
	GameState   GameState       // 当前游戏状态
	Difficulty  string          // 当前难度
	Statistics  *GameStatistics // 游戏统计信息
	hintSystem  *HintSystem     // 提示系统
}

// GameStatistics 游戏统计信息
type GameStatistics struct {
	GamesPlayed     int                        // 已玩游戏次数
	GamesCompleted  int                        // 已完成游戏次数
	TimeSpent       int64                      // 总游戏时间（秒）
	DifficultyStats map[string]*DifficultyStat // 各难度统计
}

// DifficultyStat 单个难度的统计信息
type DifficultyStat struct {
	GamesPlayed    int   // 该难度已玩次数
	GamesCompleted int   // 该难度已完成次数
	TotalTimeSpent int64 // 该难度总时间（秒）
	BestTime       int64 // 该难度最佳时间（秒）
}

// NewGameManager 创建一个新的游戏管理器
func NewGameManager() *GameManager {
	gm := &GameManager{
		GameState:  GameStateNotStarted,
		Difficulty: Easy,
		Statistics: &GameStatistics{
			GamesPlayed:     0,
			GamesCompleted:  0,
			TimeSpent:       0,
			DifficultyStats: make(map[string]*DifficultyStat),
		},
	}

	// 初始化各难度的统计信息
	gm.Statistics.DifficultyStats[Easy] = &DifficultyStat{}
	gm.Statistics.DifficultyStats[Medium] = &DifficultyStat{}
	gm.Statistics.DifficultyStats[Hard] = &DifficultyStat{}
	gm.Statistics.DifficultyStats[Expert] = &DifficultyStat{}

	return gm
}

// StartNewGame 开始一个新游戏
func (gm *GameManager) StartNewGame(difficulty string) (*Sudoku, error) {
	// 验证难度参数
	if difficulty != Easy && difficulty != Medium && difficulty != Hard && difficulty != Expert {
		return nil, errors.New("无效的难度级别")
	}

	// 创建新的数独游戏
	sudoku := NewSudoku(difficulty)
	gm.CurrentGame = sudoku
	gm.Difficulty = difficulty
	gm.GameState = GameStatePlaying
	gm.hintSystem = NewHintSystem(sudoku)

	// 更新统计信息
	gm.Statistics.GamesPlayed++
	gm.Statistics.DifficultyStats[difficulty].GamesPlayed++

	return sudoku, nil
}

// PauseGame 暂停游戏
func (gm *GameManager) PauseGame() error {
	if gm.GameState != GameStatePlaying {
		return errors.New("游戏未在进行中")
	}

	gm.GameState = GameStatePaused
	return nil
}

// ResumeGame 恢复游戏
func (gm *GameManager) ResumeGame() error {
	if gm.GameState != GameStatePaused {
		return errors.New("游戏未暂停")
	}

	gm.GameState = GameStatePlaying
	return nil
}

// CompleteGame 完成游戏
func (gm *GameManager) CompleteGame(timeSpent int64) error {
	if gm.GameState != GameStatePlaying {
		return errors.New("游戏未在进行中")
	}

	// 检查游戏是否真正完成
	if !gm.CurrentGame.IsCompleted() {
		return errors.New("数独未完成")
	}

	// 更新统计信息
	gm.GameState = GameStateCompleted
	gm.Statistics.GamesCompleted++
	gm.Statistics.TimeSpent += timeSpent

	// 更新难度统计
	diffStat := gm.Statistics.DifficultyStats[gm.Difficulty]
	diffStat.GamesCompleted++
	diffStat.TotalTimeSpent += timeSpent

	// 更新最佳时间
	if diffStat.BestTime == 0 || timeSpent < diffStat.BestTime {
		diffStat.BestTime = timeSpent
	}

	return nil
}

// QuitGame 退出游戏
func (gm *GameManager) QuitGame() {
	gm.GameState = GameStateQuit
	// 可以在这里添加清理资源的代码
}

// GetStatistics 获取游戏统计信息
func (gm *GameManager) GetStatistics() *GameStatistics {
	return gm.Statistics
}

// IsValidMove 检查移动是否有效
func (gm *GameManager) IsValidMove(row, col, value int) bool {
	if gm.CurrentGame == nil || gm.GameState != GameStatePlaying {
		return false
	}

	// 检查位置是否有效
	if row < 0 || row >= 9 || col < 0 || col >= 9 {
		return false
	}

	// 检查值是否有效
	if value < 0 || value > 9 {
		return false
	}

	// 检查是否是给定的单元格
	if gm.CurrentGame.IsGivenCell(row, col) {
		return false
	}

	// 如果是清空操作，总是允许的
	if value == 0 {
		return true
	}

	// 检查是否符合数独规则
	return gm.CurrentGame.isValid(row, col, value)
}

// MakeMove 执行移动
func (gm *GameManager) MakeMove(row, col, value int) error {
	if !gm.IsValidMove(row, col, value) {
		return errors.New("无效的移动")
	}

	// 执行移动
	if !gm.CurrentGame.SetCellValue(row, col, value) {
		return errors.New("设置值失败")
	}

	// 检查游戏是否完成
	if gm.CurrentGame.IsCompleted() {
		// 注意：这里不能直接调用CompleteGame，因为需要知道用时
		// 应该由UI层在适当的时候调用CompleteGame
		gm.GameState = GameStateCompleted
	}

	return nil
}

// GetHint 获取提示
func (gm *GameManager) GetHint() (*Hint, error) {
	if gm.CurrentGame == nil || gm.GameState != GameStatePlaying {
		return nil, errors.New("无法获取提示")
	}

	// 确保hintSystem已初始化
	if gm.hintSystem == nil {
		gm.hintSystem = NewHintSystem(gm.CurrentGame)
	}

	return gm.hintSystem.GetHint(), nil
}

// GetCurrentGame 获取当前游戏
func (gm *GameManager) GetCurrentGame() *Sudoku {
	return gm.CurrentGame
}

// GetCurrentState 获取当前游戏状态
func (gm *GameManager) GetCurrentState() GameState {
	return gm.GameState
}

// SetDifficulty 设置难度
func (gm *GameManager) SetDifficulty(difficulty string) error {
	if difficulty != Easy && difficulty != Medium && difficulty != Hard && difficulty != Expert {
		return errors.New("无效的难度级别")
	}

	gm.Difficulty = difficulty
	return nil
}

// GetDifficulty 获取当前难度
func (gm *GameManager) GetDifficulty() string {
	return gm.Difficulty
}
