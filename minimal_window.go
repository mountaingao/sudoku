package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

func main() {
	// 设置日志
	logPath := filepath.Join(os.Getenv("TEMP"), "minimal_window.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("无法打开日志文件: %v\n", err)
	} else {
		defer f.Close()
		log.SetOutput(f)
		log.Println("程序启动中...")
	}

	// 首先尝试显示一个消息框
	log.Println("显示测试消息框...")
	result := walk.MsgBox(nil, "测试", "这是一个测试消息框", walk.MsgBoxOK)
	log.Printf("消息框返回结果: %d\n", result)

	// 然后尝试创建一个非常简单的窗口
	var mainWindow *walk.MainWindow
	var label *walk.Label

	mw := MainWindow{
		Title:   "最小窗口测试",
		MinSize: Size{Width: 300, Height: 200},
		Layout:  VBox{},
		Children: []Widget{
			Label{
				AssignTo: &label,
				Text:     "窗口创建成功！",
			},
			PushButton{
				Text: "关闭",
				OnClicked: func() {
					mainWindow.Close()
				},
			},
		},
		AssignTo: &mainWindow,
	}

	log.Println("创建主窗口...")
	exitCode, err := mw.Run()
	if err != nil {
		log.Printf("主窗口运行失败: %v (退出码: %d)\n", err, exitCode)
		fmt.Printf("主窗口运行失败: %v\n", err)
		// 显示错误消息框
		walk.MsgBox(nil, "错误", fmt.Sprintf("窗口创建失败: %v", err), walk.MsgBoxOK)
	} else {
		log.Printf("主窗口成功退出，退出码: %d\n", exitCode)
	}
}
