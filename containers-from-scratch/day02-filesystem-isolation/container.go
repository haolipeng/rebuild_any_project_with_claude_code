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
	// 使用 /proc/self/exe 调用自身，并传入 "child" 参数
	cmd := exec.Command("/proc/self/exe", append([]string{"child", rootfsPath}, args...)...)

	// 连接标准输入输出，让我们能与容器交互
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 核心：设置 Namespace 隔离
	// CLONE_NEWPID: 创建新的 PID Namespace，容器内进程 PID 从 1 开始
	// CLONE_NEWNS:  创建新的 Mount Namespace，容器有独立的挂载点视图
	// CLONE_NEWUTS: 创建新的 UTS Namespace，容器有独立的主机名
	cmd.SysProcAttr = &unix.SysProcAttr{
		Cloneflags: unix.CLONE_NEWPID | unix.CLONE_NEWNS | unix.CLONE_NEWUTS,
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

// childProcess 在容器内执行的子进程
// 这个函数会在新的 Namespace 中运行
func childProcess(rootfsPath string, args []string) {
	log.Printf("容器子进程启动，PID: %d", os.Getpid())

	// 1. 切换根目录 (chroot)
	log.Printf("切换根目录到: %s", rootfsPath)
	doOrDieWithMsg(unix.Chroot(rootfsPath), "Chroot 失败")
	doOrDieWithMsg(os.Chdir("/"), "切换到根目录失败")

	// 2. 设置主机名（演示 UTS Namespace 隔离）
	hostname := "container"
	log.Printf("设置主机名为: %s", hostname)
	doOrDieWithMsg(unix.Sethostname([]byte(hostname)), "设置主机名失败")

	// 3. 挂载 /proc 文件系统
	// proc 是一个特殊的虚拟文件系统，提供进程和内核信息
	log.Printf("挂载 /proc 文件系统")
	doOrDieWithMsg(os.MkdirAll("/proc", 0755), "创建 /proc 目录失败")
	doOrDieWithMsg(
		unix.Mount("proc", "/proc", "proc", 0, ""),
		"挂载 /proc 失败",
	)

	// 4. 执行用户指定的命令
	log.Printf("执行命令: %v", args)
	cmdPath, err := exec.LookPath(args[0])
	doOrDieWithMsg(err, "查找命令失败")

	// 使用 Exec 替换当前进程
	doOrDieWithMsg(
		unix.Exec(cmdPath, args, os.Environ()),
		"执行命令失败",
	)
}
