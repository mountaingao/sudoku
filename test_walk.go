package main

import (
	"fmt"
	"os"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

func main() {
	fmt.Println("启动简单的Walk测试应用...")

	var inTE, outTE *walk.TextEdit
	var btn *walk.PushButton

	MainWindow{
		Title:   "Walk测试应用",
		MinSize: Size{Width: 600, Height: 400},
		Layout:  VBox{},
		Children: []Widget{
			HSplitter{
				Children: []Widget{
					TextEdit{
						AssignTo: &inTE,
						ReadOnly: false,
					},
					TextEdit{
						AssignTo: &outTE,
						ReadOnly: true,
					},
				},
			},
			PushButton{
				AssignTo: &btn,
				Text:     "复制",
				OnClicked: func() {
					outTE.SetText(inTE.Text())
				},
			},
		},
	}.Run()

	fmt.Println("应用结束")
	os.Exit(0)
}
