package main

import (
	"fmt"
	"log"
	"os"
)

// usage 打印使用说明
func usage() {
	fmt.Println("Gocker - Day 2: 文件系统隔离")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  gocker run <rootfs-path> <command> [args...]")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  sudo ./gocker run /path/to/alpine-rootfs /bin/sh")
	fmt.Println("  sudo ./gocker run /path/to/alpine-rootfs /bin/echo 'Hello Container'")
	fmt.Println()
	fmt.Println("新增特性:")
	fmt.Println("  - Chroot: 切换根目录，实现文件系统隔离")
	fmt.Println("  - UTS Namespace: 独立的主机名")
	fmt.Println("  - /proc 挂载: 让容器能够查看进程信息")
}

func main() {
	log.SetFlags(log.Lshortfile)

	// 检查参数数量
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	// 检查 root 权限
	// 创建 Namespace 需要 CAP_SYS_ADMIN 权限
	if os.Geteuid() != 0 {
		log.Fatal("需要 root 权限运行此程序")
	}

	// 解析命令行参数
	command := os.Args[1]

	// 执行命令
	switch command {
	case "run":
		if len(os.Args) < 4 {
			usage()
			os.Exit(1)
		}
		rootfsPath := os.Args[2]
		containerCmd := os.Args[3:]
		runContainer(rootfsPath, containerCmd)

	case "child":
		// 这是容器内的子进程入口点
		if len(os.Args) < 4 {
			log.Fatal("child 命令参数不足")
		}
		rootfsPath := os.Args[2]
		containerCmd := os.Args[3:]
		childProcess(rootfsPath, containerCmd)

	default:
		fmt.Printf("未知命令: %s\n\n", command)
		usage()
		os.Exit(1)
	}
}
