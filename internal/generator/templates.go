package generator

// 内置项目模板

// MiniDockerTemplate mini-docker 项目模板
var MiniDockerTemplate = ProjectTemplate{
	ID:          "mini-docker",
	Name:        "Mini Docker",
	Description: "简化版 Docker 容器运行时",
	RequiredTechs: []string{"namespace", "cgroup"},
	Directories: []string{
		"cmd/mini-docker",
		"internal/container",
		"internal/image",
		"internal/network",
	},
	Files: []FileTemplate{
		{
			Path: "go.mod",
			Template: `module {{.ProjectName}}

go 1.21
`,
			Desc: "Go 模块定义",
		},
		{
			Path: "cmd/mini-docker/main.go",
			Template: `package main

import (
	"fmt"
	"os"
)

// Mini Docker - 简化版容器运行时
// 学习要点:
// 1. Linux Namespace - 进程隔离
// 2. Cgroups - 资源限制
// 3. OverlayFS - 分层文件系统 (可选)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mini-docker run <command>")
			os.Exit(1)
		}
		run(os.Args[2:])
	case "ps":
		listContainers()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Mini Docker - 简化版容器运行时")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  mini-docker run <command>  运行命令在容器中")
	fmt.Println("  mini-docker ps             列出运行中的容器")
}

func run(args []string) {
	// TODO: 实现容器运行逻辑
	// 1. 创建新的 namespace
	// 2. 设置 cgroup 资源限制
	// 3. 挂载文件系统
	// 4. 执行命令
	fmt.Printf("Running: %v\n", args)
}

func listContainers() {
	// TODO: 实现容器列表
	fmt.Println("No containers running")
}
`,
			Desc: "CLI 入口，命令解析",
		},
		{
			Path: "internal/container/namespace.go",
			Template: `package container

import (
	"os"
	"os/exec"
	"syscall"
)

// CreateNamespace 创建新的命名空间
// 使用 Linux Namespace 实现进程隔离
func CreateNamespace(command string, args []string) (*exec.Cmd, error) {
	cmd := exec.Command(command, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 设置新的命名空间
	// CLONE_NEWUTS  - 主机名隔离
	// CLONE_NEWPID  - PID 隔离
	// CLONE_NEWNS   - 挂载点隔离
	// CLONE_NEWNET  - 网络隔离 (可选，需要额外配置)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
	}

	return cmd, nil
}

// SetHostname 设置容器主机名
func SetHostname(hostname string) error {
	return syscall.Sethostname([]byte(hostname))
}

// PivotRoot 切换根文件系统
func PivotRoot(newRoot string) error {
	// TODO: 实现 pivot_root
	// 这需要正确设置挂载点
	return nil
}
`,
			Desc: "Namespace 实现，进程隔离核心",
		},
		{
			Path: "internal/container/cgroup.go",
			Template: `package container

import (
	"fmt"
	"os"
	"path/filepath"
)

// CgroupManager cgroup 管理器
type CgroupManager struct {
	cgroupPath string
	pid        int
}

// NewCgroupManager 创建 cgroup 管理器
func NewCgroupManager(name string, pid int) *CgroupManager {
	// cgroup v2 路径
	cgroupPath := filepath.Join("/sys/fs/cgroup", name)
	return &CgroupManager{
		cgroupPath: cgroupPath,
		pid:        pid,
	}
}

// SetMemoryLimit 设置内存限制
func (m *CgroupManager) SetMemoryLimit(limitBytes int64) error {
	memoryMax := filepath.Join(m.cgroupPath, "memory.max")
	return os.WriteFile(memoryMax, []byte(fmt.Sprintf("%d", limitBytes)), 0644)
}

// SetCPULimit 设置 CPU 限制
func (m *CgroupManager) SetCPULimit(quota int64, period int64) error {
	cpuMax := filepath.Join(m.cgroupPath, "cpu.max")
	content := fmt.Sprintf("%d %d", quota, period)
	return os.WriteFile(cpuMax, []byte(content), 0644)
}

// AddProcess 将进程添加到 cgroup
func (m *CgroupManager) AddProcess() error {
	procsFile := filepath.Join(m.cgroupPath, "cgroup.procs")
	return os.WriteFile(procsFile, []byte(fmt.Sprintf("%d", m.pid)), 0644)
}

// Setup 初始化 cgroup
func (m *CgroupManager) Setup() error {
	// 创建 cgroup 目录
	if err := os.MkdirAll(m.cgroupPath, 0755); err != nil {
		return fmt.Errorf("failed to create cgroup: %w", err)
	}
	return nil
}

// Cleanup 清理 cgroup
func (m *CgroupManager) Cleanup() error {
	return os.Remove(m.cgroupPath)
}
`,
			Desc: "Cgroup 实现，资源限制核心",
		},
		{
			Path: "README.md",
			Template: `# {{.ProjectName}}

简化版 Docker 容器运行时，用于学习容器核心技术。

## 学习要点

- **Linux Namespace**: 进程隔离技术
- **Cgroups**: 资源限制技术
- **OverlayFS**: 分层文件系统 (高级)

## 使用方法

` + "```bash" + `
# 编译
go build -o mini-docker ./cmd/mini-docker

# 运行 (需要 root 权限)
sudo ./mini-docker run /bin/sh
` + "```" + `

## 项目结构

` + "```" + `
{{.ProjectName}}/
├── cmd/mini-docker/     # CLI 入口
├── internal/
│   ├── container/       # 容器核心实现
│   │   ├── namespace.go # Namespace 隔离
│   │   └── cgroup.go    # Cgroup 资源限制
│   ├── image/           # 镜像管理 (待实现)
│   └── network/         # 网络管理 (待实现)
└── go.mod
` + "```" + `

## 扩展练习

1. 实现 pivot_root 切换根文件系统
2. 添加网络命名空间和虚拟网卡
3. 实现简单的镜像分层存储

## 参考资料

- [Linux Namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [Cgroups v2](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html)
`,
			Desc: "项目说明文档",
		},
	},
}

// MiniGinTemplate mini-gin 项目模板
var MiniGinTemplate = ProjectTemplate{
	ID:          "mini-gin",
	Name:        "Mini Gin",
	Description: "简化版 Gin Web 框架",
	RequiredTechs: []string{"router", "middleware"},
	Directories: []string{
		"examples",
	},
	Files: []FileTemplate{
		{
			Path: "go.mod",
			Template: `module {{.ProjectName}}

go 1.21
`,
			Desc: "Go 模块定义",
		},
		{
			Path: "gin.go",
			Template: `package {{.PackageName}}

import (
	"net/http"
)

// Engine Web 框架核心引擎
type Engine struct {
	router      *Router
	middlewares []HandlerFunc
}

// HandlerFunc 处理函数类型
type HandlerFunc func(*Context)

// New 创建新的 Engine 实例
func New() *Engine {
	return &Engine{
		router:      NewRouter(),
		middlewares: make([]HandlerFunc, 0),
	}
}

// Default 创建带默认中间件的 Engine
func Default() *Engine {
	e := New()
	e.Use(Logger())
	e.Use(Recovery())
	return e
}

// Use 添加中间件
func (e *Engine) Use(middleware ...HandlerFunc) {
	e.middlewares = append(e.middlewares, middleware...)
}

// GET 注册 GET 路由
func (e *Engine) GET(path string, handler HandlerFunc) {
	e.router.AddRoute("GET", path, handler)
}

// POST 注册 POST 路由
func (e *Engine) POST(path string, handler HandlerFunc) {
	e.router.AddRoute("POST", path, handler)
}

// ServeHTTP 实现 http.Handler 接口
func (e *Engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 创建 Context
	c := NewContext(w, r)

	// 执行中间件链
	handlers := make([]HandlerFunc, 0)
	handlers = append(handlers, e.middlewares...)

	// 查找路由
	handler, params := e.router.GetRoute(r.Method, r.URL.Path)
	if handler != nil {
		c.Params = params
		handlers = append(handlers, handler)
	} else {
		handlers = append(handlers, func(c *Context) {
			c.String(http.StatusNotFound, "404 Not Found")
		})
	}

	c.handlers = handlers
	c.Next()
}

// Run 启动服务
func (e *Engine) Run(addr string) error {
	return http.ListenAndServe(addr, e)
}
`,
			Desc: "框架核心引擎",
		},
		{
			Path: "context.go",
			Template: `package {{.PackageName}}

import (
	"encoding/json"
	"net/http"
)

// Context 请求上下文
type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request
	Params  map[string]string

	// 中间件链
	handlers []HandlerFunc
	index    int

	// 存储
	Keys map[string]interface{}
}

// NewContext 创建新的 Context
func NewContext(w http.ResponseWriter, r *http.Request) *Context {
	return &Context{
		Writer:  w,
		Request: r,
		Params:  make(map[string]string),
		index:   -1,
		Keys:    make(map[string]interface{}),
	}
}

// Next 执行下一个处理函数
func (c *Context) Next() {
	c.index++
	for c.index < len(c.handlers) {
		c.handlers[c.index](c)
		c.index++
	}
}

// Abort 终止后续处理
func (c *Context) Abort() {
	c.index = len(c.handlers)
}

// Set 设置键值
func (c *Context) Set(key string, value interface{}) {
	c.Keys[key] = value
}

// Get 获取键值
func (c *Context) Get(key string) (interface{}, bool) {
	value, exists := c.Keys[key]
	return value, exists
}

// Param 获取路由参数
func (c *Context) Param(key string) string {
	return c.Params[key]
}

// Query 获取查询参数
func (c *Context) Query(key string) string {
	return c.Request.URL.Query().Get(key)
}

// PostForm 获取表单参数
func (c *Context) PostForm(key string) string {
	return c.Request.FormValue(key)
}

// String 返回字符串响应
func (c *Context) String(code int, format string, values ...interface{}) {
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(code)
	c.Writer.Write([]byte(format))
}

// JSON 返回 JSON 响应
func (c *Context) JSON(code int, obj interface{}) {
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.WriteHeader(code)
	encoder := json.NewEncoder(c.Writer)
	encoder.Encode(obj)
}

// HTML 返回 HTML 响应
func (c *Context) HTML(code int, html string) {
	c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.Writer.WriteHeader(code)
	c.Writer.Write([]byte(html))
}

// Status 设置状态码
func (c *Context) Status(code int) {
	c.Writer.WriteHeader(code)
}
`,
			Desc: "请求上下文，核心数据结构",
		},
		{
			Path: "router.go",
			Template: `package {{.PackageName}}

import (
	"strings"
)

// Router 路由器
type Router struct {
	roots    map[string]*node
	handlers map[string]HandlerFunc
}

// node 前缀树节点
type node struct {
	pattern  string           // 完整路径
	part     string           // 当前部分
	children []*node          // 子节点
	isWild   bool             // 是否模糊匹配 (:param 或 *)
}

// NewRouter 创建路由器
func NewRouter() *Router {
	return &Router{
		roots:    make(map[string]*node),
		handlers: make(map[string]HandlerFunc),
	}
}

// AddRoute 添加路由
func (r *Router) AddRoute(method, path string, handler HandlerFunc) {
	parts := parsePath(path)

	// 确保根节点存在
	if _, ok := r.roots[method]; !ok {
		r.roots[method] = &node{}
	}

	// 插入路由
	r.roots[method].insert(path, parts, 0)

	// 保存处理函数
	key := method + "-" + path
	r.handlers[key] = handler
}

// GetRoute 获取路由
func (r *Router) GetRoute(method, path string) (HandlerFunc, map[string]string) {
	searchParts := parsePath(path)
	params := make(map[string]string)

	root, ok := r.roots[method]
	if !ok {
		return nil, nil
	}

	n := root.search(searchParts, 0)
	if n != nil {
		parts := parsePath(n.pattern)
		for i, part := range parts {
			if part[0] == ':' {
				params[part[1:]] = searchParts[i]
			}
			if part[0] == '*' && len(part) > 1 {
				params[part[1:]] = strings.Join(searchParts[i:], "/")
				break
			}
		}
		key := method + "-" + n.pattern
		return r.handlers[key], params
	}

	return nil, nil
}

// insert 插入节点
func (n *node) insert(pattern string, parts []string, height int) {
	if len(parts) == height {
		n.pattern = pattern
		return
	}

	part := parts[height]
	child := n.matchChild(part)

	if child == nil {
		child = &node{
			part:   part,
			isWild: part[0] == ':' || part[0] == '*',
		}
		n.children = append(n.children, child)
	}

	child.insert(pattern, parts, height+1)
}

// search 搜索节点
func (n *node) search(parts []string, height int) *node {
	if len(parts) == height || strings.HasPrefix(n.part, "*") {
		if n.pattern == "" {
			return nil
		}
		return n
	}

	part := parts[height]
	children := n.matchChildren(part)

	for _, child := range children {
		result := child.search(parts, height+1)
		if result != nil {
			return result
		}
	}

	return nil
}

// matchChild 匹配第一个子节点
func (n *node) matchChild(part string) *node {
	for _, child := range n.children {
		if child.part == part || child.isWild {
			return child
		}
	}
	return nil
}

// matchChildren 匹配所有子节点
func (n *node) matchChildren(part string) []*node {
	nodes := make([]*node, 0)
	for _, child := range n.children {
		if child.part == part || child.isWild {
			nodes = append(nodes, child)
		}
	}
	return nodes
}

// parsePath 解析路径
func parsePath(path string) []string {
	vs := strings.Split(path, "/")
	parts := make([]string, 0)
	for _, item := range vs {
		if item != "" {
			parts = append(parts, item)
			if item[0] == '*' {
				break
			}
		}
	}
	return parts
}
`,
			Desc: "路由器，前缀树实现",
		},
		{
			Path: "middleware.go",
			Template: `package {{.PackageName}}

import (
	"fmt"
	"log"
	"runtime"
	"time"
)

// Logger 日志中间件
func Logger() HandlerFunc {
	return func(c *Context) {
		start := time.Now()

		c.Next()

		log.Printf("[%s] %s %s %v",
			c.Request.Method,
			c.Request.URL.Path,
			c.Request.RemoteAddr,
			time.Since(start),
		)
	}
}

// Recovery 恢复中间件
func Recovery() HandlerFunc {
	return func(c *Context) {
		defer func() {
			if err := recover(); err != nil {
				// 打印堆栈信息
				buf := make([]byte, 2048)
				n := runtime.Stack(buf, false)
				log.Printf("panic: %v\n%s", err, buf[:n])

				c.String(500, fmt.Sprintf("Internal Server Error: %v", err))
			}
		}()

		c.Next()
	}
}

// BasicAuth 基础认证中间件
func BasicAuth(username, password string) HandlerFunc {
	return func(c *Context) {
		user, pass, ok := c.Request.BasicAuth()
		if !ok || user != username || pass != password {
			c.Writer.Header().Set("WWW-Authenticate", "Basic realm=\"Authorization Required\"")
			c.String(401, "Unauthorized")
			c.Abort()
			return
		}
		c.Next()
	}
}

// CORS 跨域中间件
func CORS() HandlerFunc {
	return func(c *Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.Status(204)
			c.Abort()
			return
		}

		c.Next()
	}
}
`,
			Desc: "中间件实现",
		},
		{
			Path: "examples/main.go",
			Template: `package main

import (
	"{{.ProjectName}}"
)

func main() {
	// 创建带默认中间件的引擎
	r := {{.PackageName}}.Default()

	// 注册路由
	r.GET("/", func(c *{{.PackageName}}.Context) {
		c.String(200, "Hello, Mini Gin!")
	})

	r.GET("/user/:name", func(c *{{.PackageName}}.Context) {
		name := c.Param("name")
		c.JSON(200, map[string]string{
			"message": "Hello, " + name,
		})
	})

	r.POST("/login", func(c *{{.PackageName}}.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")
		c.JSON(200, map[string]string{
			"username": username,
			"password": password,
		})
	})

	// 启动服务
	r.Run(":8080")
}
`,
			Desc: "使用示例",
		},
		{
			Path: "README.md",
			Template: `# {{.ProjectName}}

简化版 Gin Web 框架，用于学习 Web 框架核心技术。

## 学习要点

- **路由器**: 前缀树实现动态路由
- **中间件**: 洋葱模型处理请求
- **Context**: 请求上下文封装

## 使用方法

` + "```go" + `
package main

import "{{.ProjectName}}"

func main() {
	r := {{.PackageName}}.Default()

	r.GET("/hello/:name", func(c *{{.PackageName}}.Context) {
		c.JSON(200, map[string]string{
			"message": "Hello, " + c.Param("name"),
		})
	})

	r.Run(":8080")
}
` + "```" + `

## 功能特性

- [x] 动态路由 (/:param, /*filepath)
- [x] 中间件支持
- [x] 日志/恢复中间件
- [x] JSON/String/HTML 响应
- [ ] 路由分组 (待实现)
- [ ] 模板渲染 (待实现)

## 扩展练习

1. 实现路由分组 (Group)
2. 添加静态文件服务
3. 实现模板渲染功能

## 参考资料

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [Go HTTP Handler](https://golang.org/pkg/net/http/)
`,
			Desc: "项目说明文档",
		},
	},
}

// TemplateRegistry 模板注册表
var TemplateRegistry = map[string]*ProjectTemplate{
	"mini-docker": &MiniDockerTemplate,
	"mini-gin":    &MiniGinTemplate,
	"mini-cli":    &MiniCLITemplate,
	"mini-redis":  &MiniRedisTemplate,
	"mini-orm":    &MiniORMTemplate,
	"mini-rpc":    &MiniRPCTemplate,
}
