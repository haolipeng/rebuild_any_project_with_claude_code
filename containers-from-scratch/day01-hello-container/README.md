# Day 1: 进程隔离 - 第一个 Namespace

> 本节目标：理解进程隔离的本质，创建第一个最简单的容器

## 📖 本节目标

通过本节学习，你将：
- 理解容器与虚拟机的本质区别
- 掌握 PID Namespace 的工作原理
- 学会使用 Linux 系统调用创建隔离的进程空间
- 创建并运行第一个容器进程

## 🔍 前置知识

- 基础的 Linux 命令
- Go 语言基础语法
- 了解进程的概念

## 💡 核心概念

### 什么是容器？

**容器不是虚拟机！** 这是理解容器的第一步。

```
虚拟机模型：
┌─────────────────────────────────┐
│  Guest OS (完整的操作系统)      │
│  ┌──────┐ ┌──────┐ ┌──────┐    │
│  │ App1 │ │ App2 │ │ App3 │    │
│  └──────┘ └──────┘ └──────┘    │
└─────────────────────────────────┘
           Hypervisor
┌─────────────────────────────────┐
│       Host OS                    │
└─────────────────────────────────┘

容器模型：
┌─────────────────────────────────┐
│  ┌──────┐ ┌──────┐ ┌──────┐    │
│  │ App1 │ │ App2 │ │ App3 │    │
│  │(容器)│ │(容器)│ │(容器)│    │
│  └──────┘ └──────┘ └──────┘    │
│       Container Runtime          │
│       (共享 Host OS 内核)        │
└─────────────────────────────────┘
```

**关键区别**：
- 虚拟机：每个 Guest OS 都有独立的内核
- 容器：所有容器共享 Host OS 的内核，只是进程被隔离了

### PID Namespace

**PID Namespace** 是 Linux 提供的一种隔离机制，让进程"以为"自己是系统中唯一的进程。

在主机上看：
```bash
$ ps aux
USER       PID  ...  COMMAND
root         1  ...  /sbin/init
root       100  ...  /usr/bin/sshd
root      1234  ...  /bin/sh  (容器进程)
```

在容器内看（使用了 PID Namespace）：
```bash
$ ps aux
USER       PID  ...  COMMAND
root         1  ...  /bin/sh  (就是主机上的 1234，但在容器内显示为 1)
```

**为什么容器内 PID=1？**

在新的 PID Namespace 中，第一个进程的 PID 自动变为 1，就像系统的 init 进程一样。

### Mount Namespace

**Mount Namespace** 让每个容器拥有独立的挂载点视图。

主机上的挂载：
```
/proc  -> 主机的 proc 文件系统
```

容器内的挂载（使用了 Mount Namespace）：
```
/proc  -> 容器自己的 proc 文件系统（只能看到容器内的进程）
```

## 🔨 代码实现

### 整体架构

Day 1 的代码非常简单，只有 3 个文件：

```
day01-hello-container/
├── main.go         # CLI 入口，解析命令行参数
├── container.go    # 容器创建逻辑（核心）
└── utils.go        # 工具函数
```

### 步骤 1: CLI 框架 (main.go)

我们需要一个简单的命令行工具，接受 `run` 命令：

```bash
sudo ./gocker run <rootfs-path> <command> [args...]
```

**实现要点**：
- 解析命令行参数
- 检查 root 权限（Namespace 创建需要 root）
- 调用容器创建函数

### 步骤 2: 容器创建 (container.go)

**核心系统调用**：

```go
cmd.SysProcAttr = &unix.SysProcAttr{
    Cloneflags: unix.CLONE_NEWPID | unix.CLONE_NEWNS,
}
```

这行代码告诉 Linux 内核：
- `CLONE_NEWPID`：创建新的 PID Namespace
- `CLONE_NEWNS`：创建新的 Mount Namespace

**执行流程**：

```
1. 创建子进程（使用 CLONE_NEWPID）
   └─> 子进程在新的 PID Namespace 中

2. 在子进程中执行用户命令
   └─> 这个命令成为容器内的 PID 1
```

### 步骤 3: 挂载 /proc

**为什么要挂载 /proc？**

/proc 是 Linux 的虚拟文件系统，包含了进程信息。如果不重新挂载，容器内的 /proc 仍然会显示主机的所有进程。

```go
unix.Mount("proc", "/proc", "proc", 0, "")
```

挂载后，容器内的 `ps aux` 只能看到容器自己的进程。

## 🚀 运行测试

### 编译

```bash
cd day01-hello-container
go build -o gocker .
```

### 测试 1: 基础运行

```bash
# 准备 Alpine rootfs（如果还没准备）
cd ../resources
bash scripts/prepare-rootfs.sh

# 运行容器
cd ../day01-hello-container
sudo ./gocker run ../resources/alpine-rootfs /bin/sh
```

你应该能看到一个 shell 提示符。

### 测试 2: 验证 PID 隔离

在容器内执行：

```bash
ps aux
```

**预期输出**：
```
PID   USER     COMMAND
    1 root     /bin/sh
    X root     ps aux
```

注意：第一个进程的 PID 是 1！

在主机上（另一个终端）：
```bash
ps aux | grep /bin/sh
```

你会看到同一个进程在主机上有不同的 PID（例如 12345）。

### 测试 3: 验证 Mount 隔离

在容器内：
```bash
ls /proc
cat /proc/1/cmdline
```

应该只能看到容器内的进程信息。

## 📊 代码解析

### main.go 解析

```go
func main() {
    // 1. 检查参数数量
    if len(os.Args) < 4 {
        usage()
        os.Exit(1)
    }

    // 2. 检查 root 权限（必需！）
    if os.Geteuid() != 0 {
        log.Fatal("需要 root 权限")
    }

    // 3. 解析参数
    command := os.Args[1]  // "run"
    rootfs := os.Args[2]   // rootfs 路径
    args := os.Args[3:]    // 要执行的命令

    // 4. 调用容器创建
    if command == "run" {
        runContainer(rootfs, args)
    }
}
```

**为什么需要 root？**
- 创建 Namespace 需要 `CAP_SYS_ADMIN` 权限
- 挂载 /proc 需要 `CAP_SYS_ADMIN` 权限
- 这些权限只有 root 用户才有

### container.go 核心逻辑

```go
func runContainer(rootfs string, args []string) {
    cmd := exec.Command(args[0], args[1:]...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    // 关键：设置 Namespace
    cmd.SysProcAttr = &unix.SysProcAttr{
        Cloneflags: unix.CLONE_NEWPID | unix.CLONE_NEWNS,
    }

    // 启动前的准备工作会在后续添加

    cmd.Run()
}
```

**深入理解 CLONE_NEWPID**：

当设置 `CLONE_NEWPID` 后：
1. 创建的子进程会在新的 PID Namespace 中
2. 子进程在新 Namespace 中的 PID 自动变为 1
3. 子进程看不到主机的其他进程

**Mount Namespace 的作用**：

```go
unix.Mount("proc", "/proc", "proc", 0, "")
```

这行代码在新的 Mount Namespace 中挂载 /proc，使其只显示当前 Namespace 的进程。

## ❓ 常见问题

### Q1: 为什么必须要 root 权限？

**A:** Linux 的 Namespace 创建需要 `CAP_SYS_ADMIN` 能力，这是内核的安全机制。普通用户不能随意创建隔离的进程空间，否则会有安全风险。

### Q2: 容器内的 PID 1 有什么特殊意义？

**A:** 在 Linux 中，PID 1 是 init 进程，负责：
- 回收孤儿进程（父进程退出的子进程）
- 处理信号（如 SIGTERM）
- 系统关闭时的清理工作

容器内的 PID 1 也承担这些责任，但范围仅限于容器内。

### Q3: 只使用 PID Namespace，容器真的隔离了吗？

**A:** 不完全。Day 1 只是第一步：
- ✅ 进程树隔离了
- ✅ /proc 视图隔离了
- ❌ 文件系统还没隔离（仍然能访问主机文件）
- ❌ 网络还没隔离
- ❌ 资源还没限制

后续的 Day 会逐步完善这些隔离。

### Q4: 如果不挂载 /proc 会怎样？

**A:** 容器内的 `ps` 命令会显示主机的所有进程，因为 /proc 还是主机的。重新挂载 /proc 是必需的。

### Q5: 为什么选择 Alpine Linux 作为 rootfs？

**A:** Alpine 的优势：
- 体积小（只有 ~3MB）
- 包含基础工具（sh, ls, ps 等）
- 下载快
- 适合容器环境

## 🎯 练习题

### 练习 1：观察进程树 (基础)

在主机上运行：
```bash
pstree -p | grep gocker
```

找到容器进程在主机进程树中的位置。

### 练习 2：查看 Namespace (进阶)

在主机上：
```bash
# 找到容器进程的 PID
ps aux | grep /bin/sh

# 查看其 Namespace
sudo ls -l /proc/<PID>/ns/
```

你会看到 pid 和 mnt 的 inode 编号与主机不同。

### 练习 3：尝试突破隔离 (挑战)

在容器内尝试：
```bash
ls /
cat /etc/hostname
```

思考：为什么还能看到主机的文件系统？这就是 Day 2 要解决的问题（Chroot）。

### 练习 4：修改代码 (实践)

尝试添加 UTS Namespace（主机名隔离）：

```go
Cloneflags: unix.CLONE_NEWPID | unix.CLONE_NEWNS | unix.CLONE_NEWUTS,
```

然后在容器内执行：
```bash
hostname test-container
hostname
```

看看能否修改主机名而不影响主机。

## 📚 进阶阅读

- [Linux Namespaces 文档](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [PID Namespace 详解](https://man7.org/linux/man-pages/man7/pid_namespaces.7.html)
- [理解 Linux /proc 文件系统](https://www.kernel.org/doc/html/latest/filesystems/proc.html)

## 🎉 总结

恭喜完成 Day 1！你已经：

- ✅ 创建了第一个隔离的进程空间
- ✅ 理解了 PID Namespace 的工作原理
- ✅ 掌握了基础的容器创建流程

**下一步**：[Day 2: 文件系统隔离](../day02-filesystem-isolation/README.md)

在 Day 2，我们将使用 Chroot 和 UTS Namespace 实现：
- 文件系统隔离（容器看不到主机文件）
- 主机名隔离（容器有独立的 hostname）

---

**代码行数统计**: ~80 行 ✅

继续加油！🚀
