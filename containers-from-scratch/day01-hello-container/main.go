package main

import (
	"fmt"
	"log"
	"os"
)

// usage 打印使用说明
func usage() {
	fmt.Println("Gocker - Day 1: 进程隔离")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  gocker run <rootfs-path> <command> [args...]")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  sudo ./gocker run /path/to/alpine-rootfs /bin/sh")
	fmt.Println("  sudo ./gocker run /path/to/alpine-rootfs /bin/echo 'Hello Container'")
}

func main() {
	log.SetFlags(log.Lshortfile)

	// 检查参数数量
	if len(os.Args) < 4 {
		usage()
		os.Exit(1)
	}

	// 检查 root 权限
	// 创建 Namespace 需要 CAP_SYS_ADMIN 权限
	if os.Geteuid() != 0 {
		log.Fatal("需要 root 权限运行此程序")
	}

	// 解析命令行参数
	command := os.Args[1] // 应该是 "run"
	rootfsPath := os.Args[2]
	containerCmd := os.Args[3:]

	// 执行命令
	switch command {
	case "run":
		runContainer(rootfsPath, containerCmd)
	default:
		fmt.Printf("未知命令: %s\n\n", command)
		usage()
		os.Exit(1)
	}
}
