package main

/*
#include <windows.h>

// 简单的消息框函数
int ShowMessageBox(const char* title, const char* message, UINT type) {
    return MessageBoxA(NULL, message, title, type);
}
*/
import "C"
import (
	"fmt"
	"unsafe"
)

func main() {
	// 显示欢迎消息框
	title := C.CString("数独游戏")
	message := C.CString("欢迎使用数独游戏！\n由于系统限制，我们无法直接显示完整的GUI界面。\n建议您使用CLI版本或尝试其他GUI实现方案。")
	defer C.free(unsafe.Pointer(title))
	defer C.free(unsafe.Pointer(message))

	C.ShowMessageBox(title, message, C.MB_OK|C.MB_ICONINFORMATION)

	// 询问用户是否继续
	title2 := C.CString("数独游戏")
	message2 := C.CString("是否要了解更多关于数独游戏的信息？")
	defer C.free(unsafe.Pointer(title2))
	defer C.free(unsafe.Pointer(message2))

	result := C.ShowMessageBox(title2, message2, C.MB_YESNO|C.MB_ICONQUESTION)
	if result == C.IDYES {
		title3 := C.CString("数独游戏信息")
		message3 := C.CString("数独是一种逻辑数字游戏，目标是在9x9网格中填入数字1-9，使每行、每列和每个3x3子网格都包含不重复的数字。\n\n支持的功能：\n- 多种难度级别\n- 游戏计时器\n- 提示功能\n- 游戏状态保存\n\n请尝试使用命令行版本或考虑其他GUI实现方案。")
		defer C.free(unsafe.Pointer(title3))
		defer C.free(unsafe.Pointer(message3))
		C.ShowMessageBox(title3, message3, C.MB_OK|C.MB_ICONINFORMATION)
	}

	fmt.Println("数独游戏演示程序已结束。")
}
