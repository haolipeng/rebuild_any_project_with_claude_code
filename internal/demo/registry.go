package demo

// Registry Demo 模板注册表
type Registry struct {
	demos map[string]*Demo
}

// NewRegistry 创建注册表
func NewRegistry() *Registry {
	r := &Registry{
		demos: make(map[string]*Demo),
	}
	r.registerBuiltinDemos()
	return r
}

// registerBuiltinDemos 注册内置 Demo 模板
func (r *Registry) registerBuiltinDemos() {
	// 容器技术 Demo
	r.demos["linux-cgroup"] = &CgroupDemo
	r.demos["overlay-filesystem"] = &OverlayFSDemo

	// Web 框架 Demo
	r.demos["context-object"] = &ContextObjectDemo

	// CLI 工具 Demo
	r.demos["command-parsing"] = &CommandParsingDemo
	r.demos["flag-handling"] = &FlagHandlingDemo

	// Linux Namespace Demo
	r.demos["linux-namespace"] = &Demo{
		ID:           "linux-namespace",
		Title:        "Linux Namespace: 进程隔离",
		Goal:         "理解容器进程隔离的原理，用 Go 创建隔离的进程空间",
		EstimatedMin: 30,
		TechID:       "linux-namespace",
		Steps: []DemoStep{
			{
				Order:       1,
				Title:       "创建基础子进程",
				Explanation: "首先，我们创建一个简单的程序，能够启动一个子进程。这是后续添加隔离特性的基础。",
				Code: `package main

import (
    "fmt"
    "os"
    "os/exec"
)

func main() {
    switch os.Args[1] {
    case "run":
        run()
    case "child":
        child()
    default:
        fmt.Println("Usage: go run main.go run")
    }
}

func run() {
    fmt.Println("[Parent] Starting child process...")
    cmd := exec.Command("/proc/self/exe", "child")
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Run()
}

func child() {
    fmt.Printf("[Child] PID: %d\n", os.Getpid())
}`,
				RunCommand: "go run main.go run",
				Expected:   "显示父进程和子进程信息，子进程 PID 是一个普通的进程号",
				Tips:       []string{"/proc/self/exe 是当前可执行文件的路径", "子进程此时还没有隔离"},
			},
			{
				Order:       2,
				Title:       "添加 PID Namespace",
				Explanation: "PID Namespace 让子进程拥有独立的进程 ID 空间。在新的 namespace 中，子进程的 PID 为 1，就像系统的 init 进程。",
				Code: `func run() {
    fmt.Println("[Parent] Starting child process...")
    cmd := exec.Command("/proc/self/exe", "child")
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.SysProcAttr = &syscall.SysProcAttr{
        Cloneflags: syscall.CLONE_NEWPID, // 新增: PID namespace
    }
    cmd.Run()
}`,
				CodeDiff:   "+ Cloneflags: syscall.CLONE_NEWPID",
				RunCommand: "sudo go run main.go run",
				Expected:   "子进程的 PID 应该显示为 1",
				Tips:       []string{"需要 root 权限创建 namespace", "子进程认为自己是系统中的第一个进程"},
			},
			{
				Order:       3,
				Title:       "添加 UTS Namespace",
				Explanation: "UTS Namespace 允许子进程拥有独立的主机名。这样容器可以有自己的 hostname。",
				Code: `cmd.SysProcAttr = &syscall.SysProcAttr{
    Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWUTS, // 新增 UTS
}

func child() {
    fmt.Printf("[Child] PID: %d\n", os.Getpid())

    // 设置主机名
    syscall.Sethostname([]byte("container"))

    // 验证主机名
    hostname, _ := os.Hostname()
    fmt.Printf("[Child] Hostname: %s\n", hostname)
}`,
				CodeDiff:   "+ syscall.CLONE_NEWUTS",
				RunCommand: "sudo go run main.go run",
				Expected:   "子进程的 hostname 显示为 'container'",
				Tips:       []string{"UTS = Unix Time-sharing System", "容器的 hostname 不会影响宿主机"},
			},
			{
				Order:       4,
				Title:       "添加 Mount Namespace",
				Explanation: "Mount Namespace 让子进程拥有独立的文件系统挂载点。这是实现容器文件系统隔离的基础。",
				Code: `cmd.SysProcAttr = &syscall.SysProcAttr{
    Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWUTS | syscall.CLONE_NEWNS,
}

func child() {
    fmt.Printf("[Child] PID: %d\n", os.Getpid())
    syscall.Sethostname([]byte("container"))

    // 挂载新的 /proc
    syscall.Mount("proc", "/proc", "proc", 0, "")

    // 在容器内运行 shell
    cmd := exec.Command("/bin/sh")
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Run()

    // 清理
    syscall.Unmount("/proc", 0)
}`,
				CodeDiff:   "+ syscall.CLONE_NEWNS",
				RunCommand: "sudo go run main.go run",
				Expected:   "在容器 shell 中运行 ps，只能看到容器内的进程",
				Tips:       []string{"CLONE_NEWNS 是最早的 namespace，所以叫 'NS'", "挂载的 /proc 只显示容器内进程"},
			},
		},
		FinalCode: `package main

import (
    "fmt"
    "os"
    "os/exec"
    "syscall"
)

func main() {
    switch os.Args[1] {
    case "run":
        run()
    case "child":
        child()
    default:
        fmt.Println("Usage: sudo go run main.go run")
    }
}

func run() {
    fmt.Println("[Parent] Starting container...")
    cmd := exec.Command("/proc/self/exe", "child")
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.SysProcAttr = &syscall.SysProcAttr{
        Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWUTS | syscall.CLONE_NEWNS,
    }
    cmd.Run()
}

func child() {
    fmt.Printf("[Container] PID: %d\n", os.Getpid())
    syscall.Sethostname([]byte("container"))
    syscall.Mount("proc", "/proc", "proc", 0, "")

    cmd := exec.Command("/bin/sh")
    cmd.Stdin = os.Stdin
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Run()

    syscall.Unmount("/proc", 0)
}`,
		Exercises: []Exercise{
			{
				Question: "为什么子进程在 PID namespace 中的 PID 是 1？",
				Hints:    []string{"想想 Linux 系统启动时的第一个进程", "PID 1 有什么特殊含义？"},
				Answer:   "在新的 PID namespace 中，第一个进程就像新系统的 init 进程，PID 从 1 开始计数",
			},
			{
				Question: "如果不挂载新的 /proc，ps 命令会显示什么？",
				Hints:    []string{"/proc 是哪个 namespace 的？", "旧的 /proc 指向哪里？"},
				Answer:   "会显示宿主机的所有进程，因为 /proc 还是挂载的宿主机的",
			},
			{
				Question: "如何让容器拥有独立的网络？",
				Hints:    []string{"还有什么 namespace？", "CLONE_NEWNET"},
				Answer:   "添加 syscall.CLONE_NEWNET 创建 Network namespace，然后配置虚拟网络设备",
			},
		},
	}

	// HTTP 路由 Demo
	r.demos["http-router"] = &Demo{
		ID:           "http-router",
		Title:        "HTTP 路由: 从零实现",
		Goal:         "理解 Web 框架路由系统的原理，实现一个简单的 HTTP 路由器",
		EstimatedMin: 20,
		TechID:       "http-router",
		Steps: []DemoStep{
			{
				Order:       1,
				Title:       "基础 HTTP 服务器",
				Explanation: "首先使用 Go 标准库创建一个最简单的 HTTP 服务器。",
				Code: `package main

import (
    "fmt"
    "net/http"
)

func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, %s!", r.URL.Path)
    })

    fmt.Println("Server running on :8080")
    http.ListenAndServe(":8080", nil)
}`,
				RunCommand: "go run main.go",
				Expected:   "访问 http://localhost:8080/world 显示 'Hello, /world!'",
				Tips:       []string{"http.HandleFunc 注册路由处理函数", "默认的 ServeMux 处理路由"},
			},
			{
				Order:       2,
				Title:       "创建自定义路由器",
				Explanation: "实现一个简单的路由器，支持注册不同路径的处理函数。",
				Code: `type Router struct {
    routes map[string]http.HandlerFunc
}

func NewRouter() *Router {
    return &Router{
        routes: make(map[string]http.HandlerFunc),
    }
}

func (r *Router) Handle(path string, handler http.HandlerFunc) {
    r.routes[path] = handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    if handler, ok := r.routes[req.URL.Path]; ok {
        handler(w, req)
        return
    }
    http.NotFound(w, req)
}`,
				RunCommand: "go run main.go",
				Expected:   "路由器可以匹配精确路径",
				Tips:       []string{"实现 http.Handler 接口只需要 ServeHTTP 方法"},
			},
			{
				Order:       3,
				Title:       "支持 HTTP 方法",
				Explanation: "扩展路由器，支持区分 GET、POST 等 HTTP 方法。",
				Code: `type Router struct {
    routes map[string]map[string]http.HandlerFunc // method -> path -> handler
}

func (r *Router) GET(path string, handler http.HandlerFunc) {
    r.addRoute("GET", path, handler)
}

func (r *Router) POST(path string, handler http.HandlerFunc) {
    r.addRoute("POST", path, handler)
}

func (r *Router) addRoute(method, path string, handler http.HandlerFunc) {
    if r.routes[method] == nil {
        r.routes[method] = make(map[string]http.HandlerFunc)
    }
    r.routes[method][path] = handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    if routes, ok := r.routes[req.Method]; ok {
        if handler, ok := routes[req.URL.Path]; ok {
            handler(w, req)
            return
        }
    }
    http.NotFound(w, req)
}`,
				RunCommand: "go run main.go",
				Expected:   "可以区分 GET 和 POST 请求",
				Tips:       []string{"二维 map 存储: 方法 -> 路径 -> 处理函数"},
			},
			{
				Order:       4,
				Title:       "支持路径参数",
				Explanation: "实现 /users/:id 这样的动态路由参数。",
				Code: `// 简单的参数提取
func extractParams(pattern, path string) (map[string]string, bool) {
    params := make(map[string]string)
    patternParts := strings.Split(pattern, "/")
    pathParts := strings.Split(path, "/")

    if len(patternParts) != len(pathParts) {
        return nil, false
    }

    for i, part := range patternParts {
        if strings.HasPrefix(part, ":") {
            // 参数部分
            paramName := part[1:]
            params[paramName] = pathParts[i]
        } else if part != pathParts[i] {
            return nil, false
        }
    }

    return params, true
}`,
				RunCommand: "go run main.go",
				Expected:   "访问 /users/123 能提取 id=123",
				Tips:       []string{":id 表示参数占位符", "真实框架使用 Trie 树提高效率"},
			},
		},
		Exercises: []Exercise{
			{
				Question: "为什么真实的路由器使用 Trie 树而不是 map？",
				Hints:    []string{"考虑路由匹配的效率", "/users/:id 和 /users/profile 如何区分？"},
				Answer:   "Trie 树可以高效处理前缀匹配和参数路由，map 只能精确匹配",
			},
		},
	}

	// 中间件 Demo
	r.demos["middleware-chain"] = &Demo{
		ID:           "middleware-chain",
		Title:        "中间件链: 请求处理管道",
		Goal:         "理解中间件的原理，实现一个支持中间件的 Web 框架核心",
		EstimatedMin: 25,
		TechID:       "middleware-chain",
		Prerequisites: []string{"http-router"},
		Steps: []DemoStep{
			{
				Order:       1,
				Title:       "理解中间件概念",
				Explanation: "中间件是包装 handler 的函数，可以在请求处理前后执行代码。",
				Code: `// 中间件类型定义
type Middleware func(http.HandlerFunc) http.HandlerFunc

// 日志中间件
func Logger(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        fmt.Printf("[%s] %s %s\n", r.Method, r.URL.Path, time.Now().Format(time.RFC3339))

        next(w, r) // 调用下一个处理函数

        fmt.Printf("[%s] %s completed in %v\n", r.Method, r.URL.Path, time.Since(start))
    }
}`,
				RunCommand: "go run main.go",
				Expected:   "每个请求都会打印日志",
				Tips:       []string{"中间件接收 handler，返回新的 handler", "next(w, r) 调用链中的下一个"},
			},
			{
				Order:       2,
				Title:       "链式调用中间件",
				Explanation: "多个中间件需要按顺序串联起来执行。",
				Code: `// 中间件链
func Chain(middlewares ...Middleware) Middleware {
    return func(final http.HandlerFunc) http.HandlerFunc {
        // 从后往前包装
        for i := len(middlewares) - 1; i >= 0; i-- {
            final = middlewares[i](final)
        }
        return final
    }
}

// 使用
handler := Chain(Logger, Auth, RateLimit)(myHandler)`,
				RunCommand: "go run main.go",
				Expected:   "中间件按顺序执行: Logger -> Auth -> RateLimit -> Handler",
				Tips:       []string{"像洋葱一样，请求穿过每一层", "从外到内执行，响应从内到外返回"},
			},
			{
				Order:       3,
				Title:       "实现认证中间件",
				Explanation: "一个实用的中间件示例：检查请求是否携带有效的认证 token。",
				Code: `func Auth(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return // 不调用 next，终止链
        }

        // 可以将用户信息存入 context
        ctx := context.WithValue(r.Context(), "user", "authenticated_user")
        next(w, r.WithContext(ctx))
    }
}`,
				RunCommand: "go run main.go",
				Expected:   "没有 token 的请求返回 401",
				Tips:       []string{"不调用 next 可以终止请求处理链", "使用 context 传递数据"},
			},
		},
		Exercises: []Exercise{
			{
				Question: "如何实现一个限流中间件？",
				Hints:    []string{"令牌桶或漏桶算法", "计数器 + 时间窗口"},
			},
		},
	}
}

// Get 获取 Demo
func (r *Registry) Get(id string) *Demo {
	return r.demos[id]
}

// GetAll 获取所有 Demo
func (r *Registry) GetAll() []*Demo {
	var demos []*Demo
	for _, demo := range r.demos {
		demos = append(demos, demo)
	}
	return demos
}

// Has 检查 Demo 是否存在
func (r *Registry) Has(id string) bool {
	_, ok := r.demos[id]
	return ok
}
