# Day 2: 文件系统隔离

## 📚 本节目标

在 Day 1 的基础上，实现容器的文件系统隔离，让容器拥有独立的根文件系统和主机名。

**新增特性：**
- ✅ Chroot: 切换根目录，实现文件系统隔离
- ✅ UTS Namespace: 容器独立的主机名
- ✅ /proc 文件系统挂载

## 🎯 学习重点

### 1. Chroot 是什么？

`chroot` 是 "change root" 的缩写，它可以改变进程看到的根目录位置。

**为什么需要 Chroot？**
- 在 Day 1 中，虽然进程被隔离，但它仍然能访问宿主机的整个文件系统
- 容器需要有自己独立的文件系统，不能看到宿主机的文件
- Chroot 让进程的 `/` 指向我们指定的目录，实现文件系统隔离

**示意图：**
```
宿主机文件系统               容器文件系统（chroot 后）
/                           /
├── bin/                    ├── bin/         <- 容器内的 /bin
├── etc/                    ├── etc/         <- 容器内的 /etc
├── home/                   ├── lib/
└── alpine-rootfs/          └── usr/
    ├── bin/
    ├── etc/
    └── lib/
```

### 2. UTS Namespace

UTS Namespace 用于隔离主机名和域名。

**作用：**
- 每个容器可以有自己的主机名
- 修改容器内的主机名不影响宿主机
- 这是容器"独立性"的一个重要体现

### 3. /proc 文件系统

`/proc` 是一个特殊的虚拟文件系统，它提供了进程和内核信息的接口。

**为什么要挂载 /proc？**
- `ps`、`top` 等命令需要读取 `/proc` 来获取进程信息
- 每个 Mount Namespace 需要自己的 `/proc` 挂载
- 这样容器内的 `ps` 只能看到容器内的进程

## 💡 实现原理

### 整体流程

```
1. 父进程（宿主机）
   └─> 创建子进程，设置 Namespace 隔离 (PID + Mount + UTS)
       └─> /proc/self/exe child <rootfs> <cmd>

2. 子进程（容器内）
   ├─> chroot(rootfs)          # 切换根目录
   ├─> chdir("/")              # 进入新的根目录
   ├─> sethostname("container") # 设置主机名
   ├─> mount /proc             # 挂载 proc 文件系统
   └─> exec(cmd)               # 执行用户命令
```

### 为什么使用 /proc/self/exe？

```go
cmd := exec.Command("/proc/self/exe", append([]string{"child", rootfsPath}, args...)...)
```

这是一个巧妙的技巧：
- `/proc/self/exe` 是一个符号链接，指向当前正在运行的程序
- 相当于程序调用自己，传入 "child" 参数
- 在子进程中，我们检查第一个参数是否是 "child"，如果是就执行容器内的初始化

**为什么不直接调用 childProcess？**
- 因为 Namespace 隔离是在子进程创建时设置的
- 我们需要一个新的进程来运行在新的 Namespace 中
- 通过 `exec.Command` 创建的进程会继承我们设置的 Namespace 参数

## 📖 代码详解

### main.go 的改动

```go
switch command {
case "run":
    // 用户输入的命令，创建容器
    runContainer(rootfsPath, containerCmd)

case "child":
    // 容器内的入口点，在新的 Namespace 中运行
    childProcess(rootfsPath, containerCmd)
}
```

这个 switch 实现了"两阶段启动"：
1. **Stage 1 (run)**: 在宿主机创建隔离的进程
2. **Stage 2 (child)**: 在容器内初始化环境并执行命令

### container.go 的核心改动

#### 1. 添加 UTS Namespace

```go
cmd.SysProcAttr = &unix.SysProcAttr{
    Cloneflags: unix.CLONE_NEWPID | unix.CLONE_NEWNS | unix.CLONE_NEWUTS,
}
```

#### 2. childProcess 函数

这是运行在容器内的代码：

```go
func childProcess(rootfsPath string, args []string) {
    // Step 1: Chroot
    unix.Chroot(rootfsPath)
    os.Chdir("/")

    // Step 2: 设置主机名
    unix.Sethostname([]byte("container"))

    // Step 3: 挂载 /proc
    unix.Mount("proc", "/proc", "proc", 0, "")

    // Step 4: 执行命令
    unix.Exec(cmdPath, args, os.Environ())
}
```

**关键点：**
- `unix.Chroot()`: 系统调用，需要 root 权限
- `os.Chdir("/")`: 必须在 chroot 后切换到新的根目录
- `unix.Sethostname()`: 只影响当前 UTS Namespace
- `unix.Mount()`: 在当前 Mount Namespace 中挂载
- `unix.Exec()`: 替换当前进程，不创建新进程

## 🧪 实践练习

### 编译和运行

```bash
# 1. 编译
bash build.sh

# 2. 运行容器
sudo ./gocker run ../resources/alpine-rootfs /bin/sh

# 3. 在容器内验证隔离
/ # hostname              # 应该显示 "container"
/ # ps aux               # 只能看到容器内的进程
/ # ls /                 # 看到的是 alpine-rootfs 的内容
/ # cat /etc/os-release  # Alpine Linux 的信息
```

### 验证文件系统隔离

在容器内执行：
```bash
# 查看根目录内容
ls /

# 尝试访问宿主机文件（应该失败）
ls /home  # Alpine rootfs 中没有 /home

# 查看进程
ps aux    # 只能看到容器内的进程
```

### 验证主机名隔离

```bash
# 在宿主机查看主机名
hostname

# 运行容器
sudo ./gocker run ../resources/alpine-rootfs /bin/sh

# 在容器内查看主机名
hostname  # 应该显示 "container"

# 退出容器后，宿主机的主机名不变
```

## 🔍 对比 Day 1 和 Day 2

| 特性 | Day 1 | Day 2 |
|------|-------|-------|
| PID 隔离 | ✅ | ✅ |
| Mount Namespace | ✅ | ✅ |
| 文件系统隔离 | ❌ 能看到宿主机文件 | ✅ 完全隔离 |
| 主机名 | ❌ 使用宿主机主机名 | ✅ 独立主机名 |
| /proc 文件系统 | ❌ | ✅ 独立的 /proc |
| 进程查看 | 不完整 | 完整 (ps 可用) |

## 📝 关键概念总结

1. **Chroot**
   - 改变进程的根目录视图
   - 需要 root 权限
   - 是容器文件系统隔离的基础

2. **UTS Namespace**
   - 隔离主机名和域名
   - 让每个容器有独立的身份标识
   - 通过 `CLONE_NEWUTS` 创建

3. **Proc 文件系统**
   - 虚拟文件系统，提供进程信息
   - 每个 Mount Namespace 需要独立挂载
   - 让 ps、top 等命令正常工作

4. **两阶段启动**
   - 父进程：创建隔离环境
   - 子进程：在隔离环境中初始化

## 🤔 思考题

1. 为什么需要在 chroot 后再 chdir("/")？
2. 如果不挂载 /proc，ps 命令会怎样？
3. unix.Exec 和 exec.Command 有什么区别？为什么这里用 unix.Exec？
4. 容器内修改主机名，为什么不影响宿主机？

## ⏭️ 下一步：Day 3

Day 3 将学习 OverlayFS，实现容器镜像的分层存储，这是 Docker 镜像的核心技术。

## 📚 参考资料

- [chroot(2) - Linux manual page](https://man7.org/linux/man-pages/man2/chroot.2.html)
- [UTS namespaces - Linux manual page](https://man7.org/linux/man-pages/man7/uts_namespaces.7.html)
- [proc(5) - Linux manual page](https://man7.org/linux/man-pages/man5/proc.5.html)

---

**代码行数统计**: ~90 行 ✅
