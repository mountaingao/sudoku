package main

/*
#include <windows.h>
#include <commctrl.h>
#include <stdlib.h>
#include <string.h>

// 声明全局变量
HWND g_hMainWindow;
HWND g_hSudokuGrid[9][9];
HWND g_hTimer;
HWND g_hStatus;
HWND g_hDifficulty;
DWORD g_dwStartTime;
DWORD g_dwTimeElapsed;
BOOL g_bIsPlaying = FALSE;

// 窗口过程回调函数
LRESULT CALLBACK SudokuWindowProc(HWND hwnd, UINT uMsg, WPARAM wParam, LPARAM lParam);

// 回调函数接口
extern void GoCellUpdate(int row, int col, char* value);
extern void GoNewGame(char* difficulty);
extern void GoGetHint();
extern void GoPauseResume();
extern void GoClearBoard();
extern void GoShowAnswer();

// 计时器回调函数
VOID CALLBACK TimerProc(HWND hwnd, UINT uMsg, UINT_PTR idEvent, DWORD dwTime) {
    if (g_bIsPlaying) {
        g_dwTimeElapsed = GetTickCount() - g_dwStartTime;
        int minutes = (g_dwTimeElapsed / 1000) / 60;
        int seconds = (g_dwTimeElapsed / 1000) % 60;
        char timeText[10];
        sprintf(timeText, "%02d:%02d", minutes, seconds);
        SetWindowText(g_hTimer, timeText);
    }
}

// 创建数独网格控件
void CreateSudokuGrid(HWND hwnd) {
    RECT rect;
    GetClientRect(hwnd, &rect);
    int cellSize = 40;
    int gridWidth = cellSize * 9 + 4; // 加上边框
    int gridHeight = cellSize * 9 + 4;
    int xStart = (rect.right - gridWidth) / 2;
    int yStart = 80;

    // 创建网格容器
    HWND hGridContainer = CreateWindow(TEXT("STATIC"), TEXT(""),
        WS_CHILD | WS_VISIBLE | SS_WHITERECT,
        xStart - 2, yStart - 2, gridWidth, gridHeight,
        hwnd, NULL, NULL, NULL);

    // 设置容器边框
    SetWindowLongPtr(hGridContainer, GWL_EXSTYLE, WS_EX_CLIENTEDGE);

    // 创建单元格
    for (int row = 0; row < 9; row++) {
        for (int col = 0; col < 9; col++) {
            int x = xStart + col * cellSize;
            int y = yStart + row * cellSize;
            int style = WS_CHILD | WS_VISIBLE | WS_BORDER | ES_CENTER | ES_NUMBER;

            // 创建编辑框
            g_hSudokuGrid[row][col] = CreateWindow(TEXT("EDIT"), TEXT(""),
                style, x, y, cellSize, cellSize,
                hwnd, (HMENU)((row << 8) | col), NULL, NULL);

            // 设置字体
            HFONT hFont = CreateFont(20, 0, 0, 0, FW_NORMAL, FALSE, FALSE, FALSE,
                DEFAULT_CHARSET, OUT_OUTLINE_PRECIS, CLIP_DEFAULT_PRECIS,
                CLEARTYPE_QUALITY, VARIABLE_PITCH, TEXT("Arial"));
            SendMessage(g_hSudokuGrid[row][col], WM_SETFONT, (WPARAM)hFont, TRUE);

            // 设置限制只能输入1-9
            SendMessage(g_hSudokuGrid[row][col], EM_LIMITTEXT, 1, 0);
        }
    }
}

// 创建控制按钮
void CreateControls(HWND hwnd) {
    RECT rect;
    GetClientRect(hwnd, &rect);

    // 难度选择下拉框
    g_hDifficulty = CreateWindow(TEXT("COMBOBOX"), TEXT(""),
        CBS_DROPDOWNLIST | WS_CHILD | WS_VISIBLE | CBS_HASSTRINGS,
        20, 20, 150, 200, hwnd, (HMENU)IDC_DIFFICULTY, NULL, NULL);

    // 添加难度选项
    SendMessage(g_hDifficulty, CB_ADDSTRING, 0, (LPARAM)TEXT("入门 (Easy)"));
    SendMessage(g_hDifficulty, CB_ADDSTRING, 0, (LPARAM)TEXT("中级 (Medium)"));
    SendMessage(g_hDifficulty, CB_ADDSTRING, 0, (LPARAM)TEXT("高级 (Hard)"));
    SendMessage(g_hDifficulty, CB_ADDSTRING, 0, (LPARAM)TEXT("专家 (Expert)"));
    SendMessage(g_hDifficulty, CB_SETCURSEL, 0, 0); // 默认选择入门

    // 新游戏按钮
    CreateWindow(TEXT("BUTTON"), TEXT("新游戏"),
        WS_CHILD | WS_VISIBLE | BS_PUSHBUTTON,
        200, 20, 80, 25, hwnd, (HMENU)IDC_NEW_GAME, NULL, NULL);

    // 提示按钮
    CreateWindow(TEXT("BUTTON"), TEXT("提示"),
        WS_CHILD | WS_VISIBLE | BS_PUSHBUTTON,
        290, 20, 80, 25, hwnd, (HMENU)IDC_HINT, NULL, NULL);

    // 暂停/继续按钮
    CreateWindow(TEXT("BUTTON"), TEXT("暂停/继续"),
        WS_CHILD | WS_VISIBLE | BS_PUSHBUTTON,
        380, 20, 100, 25, hwnd, (HMENU)IDC_PAUSE_RESUME, NULL, NULL);

    // 清空按钮
    CreateWindow(TEXT("BUTTON"), TEXT("清空"),
        WS_CHILD | WS_VISIBLE | BS_PUSHBUTTON,
        490, 20, 80, 25, hwnd, (HMENU)IDC_CLEAR, NULL, NULL);

    // 查看答案按钮
    CreateWindow(TEXT("BUTTON"), TEXT("查看答案"),
        WS_CHILD | WS_VISIBLE | BS_PUSHBUTTON,
        580, 20, 100, 25, hwnd, (HMENU)IDC_SHOW_ANSWER, NULL, NULL);

    // 计时器显示
    CreateWindow(TEXT("STATIC"), TEXT("时间:"),
        WS_CHILD | WS_VISIBLE,
        rect.right - 250, 20, 50, 25, hwnd, NULL, NULL, NULL);

    g_hTimer = CreateWindow(TEXT("STATIC"), TEXT("00:00"),
        WS_CHILD | WS_VISIBLE | SS_CENTER,
        rect.right - 200, 20, 70, 25, hwnd, NULL, NULL, NULL);

    // 状态显示
    CreateWindow(TEXT("STATIC"), TEXT("状态:"),
        WS_CHILD | WS_VISIBLE,
        rect.right - 120, 20, 50, 25, hwnd, NULL, NULL, NULL);

    g_hStatus = CreateWindow(TEXT("STATIC"), TEXT("准备就绪"),
        WS_CHILD | WS_VISIBLE,
        rect.right - 70, 20, 60, 25, hwnd, NULL, NULL, NULL);
}

// 初始化应用程序
BOOL InitApplication(HINSTANCE hInstance) {
    WNDCLASSEX wc;

    // 注册窗口类
    wc.cbSize        = sizeof(WNDCLASSEX);
    wc.style         = CS_HREDRAW | CS_VREDRAW;
    wc.lpfnWndProc   = SudokuWindowProc;
    wc.cbClsExtra    = 0;
    wc.cbWndExtra    = 0;
    wc.hInstance     = hInstance;
    wc.hIcon         = LoadIcon(NULL, IDI_APPLICATION);
    wc.hCursor       = LoadCursor(NULL, IDC_ARROW);
    wc.hbrBackground = (HBRUSH)(COLOR_WINDOW+1);
    wc.lpszMenuName  = NULL;
    wc.lpszClassName = TEXT("SudokuWindowClass");
    wc.hIconSm       = LoadIcon(NULL, IDI_APPLICATION);

    return RegisterClassEx(&wc);
}

// 创建主窗口
HWND CreateMainWindow(HINSTANCE hInstance) {
    return CreateWindowEx(
        0,
        TEXT("SudokuWindowClass"),
        TEXT("数独游戏"),
        WS_OVERLAPPEDWINDOW & ~WS_THICKFRAME, // 不可调整大小
        CW_USEDEFAULT, CW_USEDEFAULT, 800, 600,
        NULL, NULL, hInstance, NULL
    );
}

// 更新单元格
void UpdateCell(int row, int col, char* value, BOOL isGiven) {
    if (row >= 0 && row < 9 && col >= 0 && col < 9) {
        SetWindowTextA(g_hSudokuGrid[row][col], value);

        // 设置是否只读
        DWORD style = GetWindowLong(g_hSudokuGrid[row][col], GWL_STYLE);
        if (isGiven) {
            style |= ES_READONLY;
            SetWindowTextColor(g_hSudokuGrid[row][col], RGB(0, 0, 0)); // 黑色
        } else {
            style &= ~ES_READONLY;
            SetWindowTextColor(g_hSudokuGrid[row][col], RGB(0, 0, 255)); // 蓝色
        }
        SetWindowLong(g_hSudokuGrid[row][col], GWL_STYLE, style);
    }
}

// 更新状态
void UpdateStatus(char* statusText, char* timeText) {
    SetWindowTextA(g_hStatus, statusText);
    if (timeText != NULL) {
        SetWindowTextA(g_hTimer, timeText);
    }
}

// 设置游戏状态
void SetGamePlaying(BOOL isPlaying) {
    g_bIsPlaying = isPlaying;
    if (isPlaying) {
        g_dwStartTime = GetTickCount() - g_dwTimeElapsed;
    }
}

// 获取当前难度
void GetCurrentDifficulty(char* buffer, int bufferSize) {
    int index = SendMessage(g_hDifficulty, CB_GETCURSEL, 0, 0);
    if (index == 0) {
        strcpy_s(buffer, bufferSize, "easy");
    } else if (index == 1) {
        strcpy_s(buffer, bufferSize, "medium");
    } else if (index == 2) {
        strcpy_s(buffer, bufferSize, "hard");
    } else if (index == 3) {
        strcpy_s(buffer, bufferSize, "expert");
    } else {
        strcpy_s(buffer, bufferSize, "easy");
    }
}
*/
import "C"
import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"unsafe"

	"sudoku/core"
)

// 窗口常量
const (
	IDC_DIFFICULTY   = 1001
	IDC_NEW_GAME     = 1002
	IDC_HINT         = 1003
	IDC_PAUSE_RESUME = 1004
	IDC_CLEAR        = 1005
	IDC_SHOW_ANSWER  = 1006
	WM_SUDOKU_UPDATE = WM_USER + 100
)

// 定义消息常量
const WM_USER = 0x0400

// WinSudokuApp Windows API版数独应用结构体
type WinSudokuApp struct {
	GameManager *core.GameManager
}

// NewWinSudokuApp 创建一个新的Windows API数独应用实例
func NewWinSudokuApp() *WinSudokuApp {
	return &WinSudokuApp{
		GameManager: core.NewGameManager(),
	}
}

//export GoCellUpdate
func GoCellUpdate(row, col C.int, value *C.char) {
	app := GetApp()
	if app == nil {
		return
	}

	if app.GameManager.GetCurrentState() != core.GameStatePlaying {
		return
	}

	// 转换值
	valueStr := C.GoString(value)
	numValue := 0
	if valueStr != "" {
		num, err := strconv.Atoi(valueStr)
		if err != nil || num < 1 || num > 9 {
			return
		}
		numValue = num
	}

	// 执行移动
	err := app.GameManager.MakeMove(int(row), int(col), numValue)
	if err != nil {
		log.Printf("移动无效: %v\n", err)
		// 清除无效输入
		emptyValue := C.CString("")
		defer C.free(unsafe.Pointer(emptyValue))
		C.UpdateCell(C.int(row), C.int(col), emptyValue, C.FALSE)
		return
	}

	// 检查游戏是否完成
	if app.GameManager.GetCurrentState() == core.GameStateCompleted {
		app.GameManager.CompleteGame(0)
		statusText := C.CString("恭喜！完成数独！")
		defer C.free(unsafe.Pointer(statusText))
		C.UpdateStatus(statusText, nil)
		C.SetGamePlaying(C.FALSE)
	}
}

//export GoNewGame
func GoNewGame(difficulty *C.char) {
	app := GetApp()
	if app == nil {
		return
	}

	diffStr := C.GoString(difficulty)
	// 创建新的数独游戏
	sudoku, err := app.GameManager.StartNewGame(diffStr)
	if err != nil {
		errorText := C.CString(fmt.Sprintf("错误: %v", err))
		defer C.free(unsafe.Pointer(errorText))
		C.UpdateStatus(errorText, nil)
		return
	}

	// 重置计时器
	C.g_dwTimeElapsed = 0
	C.SetWindowTextA(C.g_hTimer, C.CString("00:00"))
	C.UpdateStatus(C.CString("游戏开始"), nil)

	// 填充数独面板
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			value := sudoku.GetCellValue(row, col)
			isGiven := sudoku.IsGivenCell(row, col)
			valueStr := ""
			if value != 0 {
				valueStr = strconv.Itoa(value)
			}

			cValue := C.CString(valueStr)
			defer C.free(unsafe.Pointer(cValue))
			C.UpdateCell(C.int(row), C.int(col), cValue, C.BOOL(isGiven))
		}
	}

	// 开始游戏
	C.SetGamePlaying(C.TRUE)
}

//export GoGetHint
func GoGetHint() {
	app := GetApp()
	if app == nil {
		return
	}

	hint, err := app.GameManager.GetHint()
	if err != nil {
		errorText := C.CString(fmt.Sprintf("提示错误: %v", err))
		defer C.free(unsafe.Pointer(errorText))
		C.UpdateStatus(errorText, nil)
		return
	}

	if hint != nil {
		// 显示提示
		valueStr := strconv.Itoa(hint.Value)
		cValue := C.CString(valueStr)
		defer C.free(unsafe.Pointer(cValue))
		C.UpdateCell(C.int(hint.Row), C.int(hint.Col), cValue, C.FALSE)

		// 执行移动
		app.GameManager.MakeMove(hint.Row, hint.Col, hint.Value)

		// 显示提示信息
		hintText := C.CString(fmt.Sprintf("提示: %s", hint.Strategy))
		defer C.free(unsafe.Pointer(hintText))
		C.UpdateStatus(hintText, nil)

		// 检查游戏是否完成
		if app.GameManager.GetCurrentState() == core.GameStateCompleted {
			app.GameManager.CompleteGame(0)
			statusText := C.CString("恭喜！完成数独！")
			defer C.free(unsafe.Pointer(statusText))
			C.UpdateStatus(statusText, nil)
			C.SetGamePlaying(C.FALSE)
		}
	}
}

//export GoPauseResume
func GoPauseResume() {
	app := GetApp()
	if app == nil {
		return
	}

	if app.GameManager.GetCurrentState() == core.GameStatePlaying {
		app.GameManager.PauseGame()
		C.UpdateStatus(C.CString("游戏已暂停"), nil)
		C.SetGamePlaying(C.FALSE)
	} else if app.GameManager.GetCurrentState() == core.GameStatePaused {
		app.GameManager.ResumeGame()
		C.UpdateStatus(C.CString("游戏继续"), nil)
		C.SetGamePlaying(C.TRUE)
	}
}

//export GoClearBoard
func GoClearBoard() {
	app := GetApp()
	if app == nil {
		return
	}

	if app.GameManager.GetCurrentState() != core.GameStatePlaying {
		C.UpdateStatus(C.CString("游戏未进行中"), nil)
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
				C.UpdateCell(C.int(row), C.int(col), C.CString(""), C.FALSE)
			}
		}
	}
	C.UpdateStatus(C.CString("已清空"), nil)
}

//export GoShowAnswer
func GoShowAnswer() {
	app := GetApp()
	if app == nil {
		return
	}

	if app.GameManager.GetCurrentState() != core.GameStatePlaying {
		C.UpdateStatus(C.CString("游戏未进行中"), nil)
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
			valueStr := strconv.Itoa(value)
			cValue := C.CString(valueStr)
			defer C.free(unsafe.Pointer(cValue))
			C.UpdateCell(C.int(row), C.int(col), cValue, C.FALSE)
		}
	}
	C.UpdateStatus(C.CString("已显示答案"), nil)
	C.SetGamePlaying(C.FALSE)
	app.GameManager.QuitGame()
}

// 全局应用实例
var globalApp *WinSudokuApp

// GetApp 获取应用实例
func GetApp() *WinSudokuApp {
	return globalApp
}

func main() {
	// 设置日志
	logPath := filepath.Join(os.Getenv("TEMP"), "winapi_sudoku.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Println("程序启动中...")
	}

	// 创建应用实例
	globalApp = NewWinSudokuApp()

	// 获取当前进程实例
	hInstance := C.GetModuleHandle(nil)

	// 初始化应用程序
	if !C.InitApplication(hInstance) {
		log.Println("初始化应用程序失败")
		return
	}

	// 创建主窗口
	C.g_hMainWindow = C.CreateMainWindow(hInstance)
	if C.g_hMainWindow == nil {
		log.Println("创建主窗口失败")
		return
	}

	// 显示窗口
	C.ShowWindow(C.g_hMainWindow, C.SW_SHOW)
	C.UpdateWindow(C.g_hMainWindow)

	// 创建计时器
	C.SetTimer(C.g_hMainWindow, 1, 1000, C.TimerProc)

	// 运行消息循环
	var msg C.MSG
	for C.GetMessage(&msg, nil, 0, 0) > 0 {
		C.TranslateMessage(&msg)
		C.DispatchMessage(&msg)
	}
}
