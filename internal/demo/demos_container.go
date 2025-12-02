package demo

// 容器相关 Demo 定义

// CgroupDemo Linux Cgroup Demo
var CgroupDemo = Demo{
	ID:            "linux-cgroup",
	Title:         "Linux Cgroup: 资源限制",
	Goal:          "理解容器资源限制的原理，用 Go 实现 CPU 和内存限制",
	EstimatedMin:  25,
	TechID:        "linux-cgroup",
	Prerequisites: []string{"linux-namespace"},
	Steps: []DemoStep{
		{
			Order:       1,
			Title:       "理解 Cgroup 概念",
			Explanation: "Cgroup (Control Groups) 是 Linux 内核提供的资源限制机制。它可以限制进程组的 CPU、内存、IO 等资源使用。",
			Code: `// Cgroup v2 的文件系统结构
// /sys/fs/cgroup/
// ├── cgroup.controllers    # 可用的控制器列表
// ├── cgroup.procs          # 属于这个 cgroup 的进程 PID
// ├── cpu.max               # CPU 限制
// ├── memory.max            # 内存限制
// └── <子cgroup>/           # 子 cgroup 目录

// 查看可用的控制器
// cat /sys/fs/cgroup/cgroup.controllers
// 输出: cpuset cpu io memory hugetlb pids rdma misc`,
			RunCommand: "cat /sys/fs/cgroup/cgroup.controllers",
			Expected:   "显示可用的 cgroup 控制器列表",
			Tips:       []string{"Cgroup v2 是统一层级结构", "每个控制器管理一种资源"},
		},
		{
			Order:       2,
			Title:       "创建 Cgroup",
			Explanation: "通过在 /sys/fs/cgroup 下创建目录来创建新的 cgroup。",
			Code: `package main

import (
    "fmt"
    "os"
    "path/filepath"
)

const cgroupPath = "/sys/fs/cgroup/my-container"

func createCgroup() error {
    // 创建 cgroup 目录
    if err := os.MkdirAll(cgroupPath, 0755); err != nil {
        return fmt.Errorf("failed to create cgroup: %w", err)
    }
    fmt.Println("Cgroup created at:", cgroupPath)
    return nil
}

func removeCgroup() error {
    return os.Remove(cgroupPath)
}

func main() {
    if err := createCgroup(); err != nil {
        fmt.Println("Error:", err)
        return
    }
    defer removeCgroup()

    // 列出 cgroup 内容
    entries, _ := os.ReadDir(cgroupPath)
    for _, e := range entries {
        fmt.Println(" -", e.Name())
    }
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "创建 cgroup 目录并显示其中的控制文件",
			Tips:       []string{"需要 root 权限", "目录自动包含控制文件"},
		},
		{
			Order:       3,
			Title:       "设置内存限制",
			Explanation: "通过写入 memory.max 文件来限制进程可用内存。",
			Code: `func setMemoryLimit(limitMB int) error {
    memoryMax := filepath.Join(cgroupPath, "memory.max")
    limit := fmt.Sprintf("%d", limitMB*1024*1024) // 转换为字节
    return os.WriteFile(memoryMax, []byte(limit), 0644)
}

func main() {
    createCgroup()
    defer removeCgroup()

    // 设置 50MB 内存限制
    if err := setMemoryLimit(50); err != nil {
        fmt.Println("Failed to set memory limit:", err)
        return
    }

    // 验证设置
    data, _ := os.ReadFile(filepath.Join(cgroupPath, "memory.max"))
    fmt.Printf("Memory limit set to: %s bytes\n", string(data))
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "显示内存限制已设置为 52428800 字节 (50MB)",
			Tips:       []string{"memory.max 的值以字节为单位", "写入 'max' 表示无限制"},
		},
		{
			Order:       4,
			Title:       "设置 CPU 限制",
			Explanation: "通过 cpu.max 限制 CPU 使用率。格式为 'quota period'，表示在 period 微秒内最多使用 quota 微秒。",
			Code: `func setCPULimit(quotaPercent int) error {
    cpuMax := filepath.Join(cgroupPath, "cpu.max")
    period := 100000 // 100ms
    quota := period * quotaPercent / 100
    content := fmt.Sprintf("%d %d", quota, period)
    return os.WriteFile(cpuMax, []byte(content), 0644)
}

func main() {
    createCgroup()
    defer removeCgroup()

    // 限制 CPU 使用率为 50%
    if err := setCPULimit(50); err != nil {
        fmt.Println("Failed to set CPU limit:", err)
        return
    }

    data, _ := os.ReadFile(filepath.Join(cgroupPath, "cpu.max"))
    fmt.Printf("CPU limit: %s\n", string(data))
    // 输出: 50000 100000 (在 100ms 周期内最多用 50ms)
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "CPU 限制设置为 50000 100000",
			Tips:       []string{"50000/100000 = 50% CPU", "可以超过 100% 表示多核"},
		},
		{
			Order:       5,
			Title:       "将进程加入 Cgroup",
			Explanation: "将进程 PID 写入 cgroup.procs 文件，使其受到资源限制。",
			Code: `func addProcess(pid int) error {
    procsFile := filepath.Join(cgroupPath, "cgroup.procs")
    return os.WriteFile(procsFile, []byte(fmt.Sprintf("%d", pid)), 0644)
}

func main() {
    createCgroup()
    defer removeCgroup()

    setMemoryLimit(50)
    setCPULimit(50)

    // 将当前进程加入 cgroup
    if err := addProcess(os.Getpid()); err != nil {
        fmt.Println("Failed to add process:", err)
        return
    }

    fmt.Printf("Process %d added to cgroup\n", os.Getpid())

    // 运行一个消耗 CPU 的任务
    fmt.Println("Running CPU-intensive task (limited to 50%)...")
    for i := 0; i < 100000000; i++ {
        _ = i * i
    }
    fmt.Println("Done!")
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "进程受到 CPU 限制，运行速度明显变慢",
			Tips:       []string{"写入 PID 后立即生效", "子进程自动继承 cgroup"},
		},
	},
	FinalCode: `package main

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strconv"
    "syscall"
)

const cgroupPath = "/sys/fs/cgroup/my-container"

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: sudo go run main.go run <command>")
        return
    }

    switch os.Args[1] {
    case "run":
        run(os.Args[2:])
    case "child":
        child(os.Args[2:])
    }
}

func run(args []string) {
    // 创建 cgroup
    os.MkdirAll(cgroupPath, 0755)
    defer os.Remove(cgroupPath)

    // 设置限制
    os.WriteFile(filepath.Join(cgroupPath, "memory.max"), []byte("52428800"), 0644) // 50MB
    os.WriteFile(filepath.Join(cgroupPath, "cpu.max"), []byte("50000 100000"), 0644) // 50%

    cmd := exec.Command("/proc/self/exe", append([]string{"child"}, args...)...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.SysProcAttr = &syscall.SysProcAttr{
        Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWUTS | syscall.CLONE_NEWNS,
    }
    cmd.Run()
}

func child(args []string) {
    // 将自己加入 cgroup
    os.WriteFile(filepath.Join(cgroupPath, "cgroup.procs"),
        []byte(strconv.Itoa(os.Getpid())), 0644)

    syscall.Sethostname([]byte("container"))
    syscall.Mount("proc", "/proc", "proc", 0, "")
    defer syscall.Unmount("/proc", 0)

    cmd := exec.Command(args[0], args[1:]...)
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Run()
}`,
	Exercises: []Exercise{
		{
			Question: "如何限制容器的 IO 带宽？",
			Hints:    []string{"查看 io.max 文件", "格式为 'MAJ:MIN rbps=xxx wbps=xxx'"},
			Answer:   "写入 io.max 文件，指定设备号和读写速度限制",
		},
		{
			Question: "为什么子进程会自动继承父进程的 cgroup？",
			Hints:    []string{"fork 的行为", "cgroup 的设计原理"},
			Answer:   "fork 时子进程默认属于父进程的 cgroup，这是 cgroup 的设计，方便管理进程树",
		},
	},
}

// OverlayFSDemo OverlayFS Demo
var OverlayFSDemo = Demo{
	ID:            "overlay-filesystem",
	Title:         "OverlayFS: 分层文件系统",
	Goal:          "理解容器镜像分层存储的原理，用 Go 实现 OverlayFS 挂载",
	EstimatedMin:  30,
	TechID:        "overlay-filesystem",
	Prerequisites: []string{"linux-namespace"},
	Steps: []DemoStep{
		{
			Order:       1,
			Title:       "理解 OverlayFS 概念",
			Explanation: "OverlayFS 是一种联合文件系统，可以将多个目录叠加成一个目录。Docker 镜像的分层就是基于此实现。",
			Code: `// OverlayFS 结构
//
// merged (合并视图 - 容器看到的)
//    ↑
// upper (可写层 - 容器的修改)
//    ↑
// lower (只读层 - 镜像层)
//
// 读取: 从上往下查找
// 写入: 只写入 upper 层 (Copy-on-Write)

// 手动挂载 OverlayFS
// mount -t overlay overlay \
//   -o lowerdir=/lower,upperdir=/upper,workdir=/work \
//   /merged`,
			RunCommand: "",
			Expected:   "理解 OverlayFS 的分层结构",
			Tips:       []string{"lower 可以有多层，用 : 分隔", "work 目录用于原子操作"},
		},
		{
			Order:       2,
			Title:       "准备目录结构",
			Explanation: "创建 OverlayFS 需要的目录：lower (只读层)、upper (可写层)、work (工作目录)、merged (合并视图)。",
			Code: `package main

import (
    "fmt"
    "os"
    "path/filepath"
)

func setupDirs(base string) error {
    dirs := []string{"lower", "upper", "work", "merged"}
    for _, dir := range dirs {
        path := filepath.Join(base, dir)
        if err := os.MkdirAll(path, 0755); err != nil {
            return err
        }
    }
    return nil
}

func main() {
    base := "/tmp/overlay-demo"
    if err := setupDirs(base); err != nil {
        fmt.Println("Error:", err)
        return
    }

    // 在 lower 层创建一些文件 (模拟镜像内容)
    os.WriteFile(filepath.Join(base, "lower/hello.txt"),
        []byte("Hello from image!"), 0644)
    os.WriteFile(filepath.Join(base, "lower/config.txt"),
        []byte("original config"), 0644)

    fmt.Println("Directories created at:", base)
    fmt.Println("Lower layer files:")
    entries, _ := os.ReadDir(filepath.Join(base, "lower"))
    for _, e := range entries {
        fmt.Println(" -", e.Name())
    }
}`,
			RunCommand: "go run main.go",
			Expected:   "创建目录结构和 lower 层的测试文件",
			Tips:       []string{"lower 层模拟镜像的只读内容", "实际镜像可能有多个 lower 层"},
		},
		{
			Order:       3,
			Title:       "挂载 OverlayFS",
			Explanation: "使用 syscall.Mount 挂载 OverlayFS。",
			Code: `import "syscall"

func mountOverlay(base string) error {
    lower := filepath.Join(base, "lower")
    upper := filepath.Join(base, "upper")
    work := filepath.Join(base, "work")
    merged := filepath.Join(base, "merged")

    opts := fmt.Sprintf("lowerdir=%s,upperdir=%s,workdir=%s", lower, upper, work)

    return syscall.Mount("overlay", merged, "overlay", 0, opts)
}

func unmountOverlay(base string) error {
    return syscall.Unmount(filepath.Join(base, "merged"), 0)
}

func main() {
    base := "/tmp/overlay-demo"
    setupDirs(base)

    // 创建 lower 层文件
    os.WriteFile(filepath.Join(base, "lower/hello.txt"),
        []byte("Hello from image!"), 0644)

    // 挂载
    if err := mountOverlay(base); err != nil {
        fmt.Println("Mount failed:", err)
        return
    }
    defer unmountOverlay(base)

    // 查看 merged 目录
    fmt.Println("Merged view:")
    entries, _ := os.ReadDir(filepath.Join(base, "merged"))
    for _, e := range entries {
        fmt.Println(" -", e.Name())
    }
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "merged 目录显示 lower 层的文件",
			Tips:       []string{"需要 root 权限挂载", "merged 是联合视图"},
		},
		{
			Order:       4,
			Title:       "Copy-on-Write 机制",
			Explanation: "在 merged 中修改文件时，文件会被复制到 upper 层再修改，lower 层保持不变。",
			Code: `func main() {
    base := "/tmp/overlay-demo"
    setupDirs(base)

    // lower 层原始文件
    os.WriteFile(filepath.Join(base, "lower/config.txt"),
        []byte("original config"), 0644)

    mountOverlay(base)
    defer unmountOverlay(base)

    // 在 merged 中修改文件 (实际写入 upper)
    os.WriteFile(filepath.Join(base, "merged/config.txt"),
        []byte("modified config"), 0644)

    // 在 merged 中创建新文件
    os.WriteFile(filepath.Join(base, "merged/new.txt"),
        []byte("new file"), 0644)

    fmt.Println("Lower layer (unchanged):")
    data, _ := os.ReadFile(filepath.Join(base, "lower/config.txt"))
    fmt.Printf("  config.txt: %s\n", data)

    fmt.Println("\nUpper layer (changes):")
    entries, _ := os.ReadDir(filepath.Join(base, "upper"))
    for _, e := range entries {
        data, _ := os.ReadFile(filepath.Join(base, "upper", e.Name()))
        fmt.Printf("  %s: %s\n", e.Name(), data)
    }

    fmt.Println("\nMerged view:")
    data, _ = os.ReadFile(filepath.Join(base, "merged/config.txt"))
    fmt.Printf("  config.txt: %s\n", data)
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "lower 层不变，修改出现在 upper 层",
			Tips:       []string{"这就是 Copy-on-Write", "容器重启后 upper 层可以清空"},
		},
		{
			Order:       5,
			Title:       "删除文件的处理",
			Explanation: "在 OverlayFS 中删除 lower 层文件时，会在 upper 层创建一个 'whiteout' 文件来遮挡。",
			Code: `func main() {
    base := "/tmp/overlay-demo"
    setupDirs(base)

    os.WriteFile(filepath.Join(base, "lower/to-delete.txt"),
        []byte("will be deleted"), 0644)

    mountOverlay(base)
    defer unmountOverlay(base)

    fmt.Println("Before delete:")
    entries, _ := os.ReadDir(filepath.Join(base, "merged"))
    for _, e := range entries {
        fmt.Println(" -", e.Name())
    }

    // 删除文件
    os.Remove(filepath.Join(base, "merged/to-delete.txt"))

    fmt.Println("\nAfter delete:")
    entries, _ = os.ReadDir(filepath.Join(base, "merged"))
    for _, e := range entries {
        fmt.Println(" -", e.Name())
    }

    // 查看 upper 层的 whiteout 文件
    fmt.Println("\nUpper layer (whiteout):")
    info, err := os.Stat(filepath.Join(base, "upper/to-delete.txt"))
    if err == nil {
        fmt.Printf("  to-delete.txt: mode=%v\n", info.Mode())
    }
}`,
			RunCommand: "sudo go run main.go",
			Expected:   "删除后 merged 中看不到文件，upper 中有 whiteout 标记",
			Tips:       []string{"whiteout 是字符设备文件 (0,0)", "用于遮挡 lower 层的文件"},
		},
	},
	Exercises: []Exercise{
		{
			Question: "如何实现多层镜像？",
			Hints:    []string{"多个 lower 层", "lowerdir=layer3:layer2:layer1"},
			Answer:   "在 lowerdir 中用冒号分隔多个目录，越前面的层优先级越高",
		},
		{
			Question: "为什么 Docker 镜像可以共享基础层？",
			Hints:    []string{"lower 层是只读的", "不同容器可以共用"},
			Answer:   "因为 lower 层只读且不会被修改，多个容器可以共用同一个基础镜像层，节省存储空间",
		},
	},
}
