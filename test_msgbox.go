package main

import (
	"fmt"

	"github.com/lxn/walk"
)

func main() {
	fmt.Println("测试消息框功能...")
	// 尝试显示一个简单的消息框
	result := walk.MsgBox(nil, "测试消息框", "这是一个测试消息", walk.MsgBoxOK)
	fmt.Printf("消息框返回结果: %d\n", result)
	fmt.Println("测试完成")
}
