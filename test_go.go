package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("这是一个测试程序")
	pwd, _ := os.Getwd()
	fmt.Println("当前工作目录:", pwd)
	fmt.Println("Go版本:")
	fmt.Println("文件系统测试:")
	// 列出当前目录的文件
	files, err := os.ReadDir(".")
	if err != nil {
		fmt.Println("读取目录失败:", err)
	} else {
		fmt.Println("当前目录文件:")
		for _, file := range files {
			fmt.Println("- ", file.Name(), " (目录: ", file.IsDir(), ")")
		}
	}
}
