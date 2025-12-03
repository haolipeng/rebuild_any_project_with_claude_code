package main

import (
	"log"
	"os"
)

// fileExists 检查文件或目录是否存在
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// doOrDie 执行操作，如果失败则退出程序
// 这是一个辅助函数，用于简化错误处理
func doOrDie(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// doOrDieWithMsg 执行操作，如果失败则打印消息并退出
func doOrDieWithMsg(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}
