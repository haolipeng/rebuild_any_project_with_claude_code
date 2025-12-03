package main

import (
	"log"
	"os"
	"os/exec"

	"golang.org/x/sys/unix"
)

// runContainer 创建并运行容器
// rootfsPath: 容器的根文件系统路径
// args: 在容器内要执行的命令及参数
func runContainer(rootfsPath string, args []string) {
	log.Printf("开始运行容器")
	log.Printf("Rootfs: %s", rootfsPath)
	log.Printf("命令: %v", args)

	// 准备要在容器内执行的命令
	cmd := exec.Command(args[0], args[1:]...)

	// 连接标准输入输出，让我们能与容器交互
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 核心：设置 Namespace 隔离
	// CLONE_NEWPID: 创建新的 PID Namespace，容器内进程 PID 从 1 开始
	// CLONE_NEWNS:  创建新的 Mount Namespace，容器有独立的挂载点视图
	cmd.SysProcAttr = &unix.SysProcAttr{
		Cloneflags: unix.CLONE_NEWPID | unix.CLONE_NEWNS,
	}

	// 启动容器进程
	if err := cmd.Start(); err != nil {
		log.Fatalf("启动容器失败: %v", err)
	}

	// 等待容器进程结束
	if err := cmd.Wait(); err != nil {
		log.Fatalf("容器运行出错: %v", err)
	}

	log.Printf("容器已退出")
}
