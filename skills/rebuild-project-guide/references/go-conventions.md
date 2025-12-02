# Go 编码规范速查

Go 初学者必读的编码规范，帮助你写出地道的 Go 代码。

## 1. 命名规范

### 包名
```go
// ✅ 正确：小写、简短、无下划线
package http
package json
package strconv

// ❌ 错误
package myPackage    // 不要驼峰
package my_package   // 不要下划线
package util         // 太泛，不要用 util/common/misc
```

### 变量和函数
```go
// ✅ 正确：驼峰命名
var userName string
var maxRetryCount int
func parseJSON() {}
func handleRequest() {}

// ❌ 错误
var user_name string   // 不要下划线
var UserName string    // 非导出不要大写开头
```

### 导出规则（最重要！）
```go
// 首字母大写 = 公开（其他包可访问）
// 首字母小写 = 私有（仅当前包可访问）

type User struct {      // ✅ 公开的结构体
    Name string         // ✅ 公开的字段
    age  int            // ✅ 私有的字段
}

func NewUser() *User {} // ✅ 公开的函数（构造函数）
func validate() {}      // ✅ 私有的函数
```

### 接口命名
```go
// 单方法接口：动词 + er
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type Closer interface {
    Close() error
}

// 多方法接口：描述性名词
type ReadWriter interface {
    Reader
    Writer
}
```

### 常见缩写（保持一致）
```go
// ✅ 正确：全大写或全小写
var userID string      // ID 不是 Id
var httpServer *Server // HTTP 不是 Http
var urlPath string     // URL 不是 Url
var apiKey string      // API 不是 Api

// ❌ 错误
var oderId string      // 应该是 ID
var httpServer         // HTTP 应该大写
```

## 2. 代码格式

### 必须使用 gofmt
```bash
# 格式化单个文件
gofmt -w main.go

# 格式化整个项目
gofmt -w .

# 推荐：使用 goimports（自动管理 import）
go install golang.org/x/tools/cmd/goimports@latest
goimports -w .
```

### 大括号不换行
```go
// ✅ 正确：Go 风格
func main() {
    if err != nil {
        return err
    }
}

// ❌ 错误：C# / Java 风格
func main()
{
    if err != nil
    {
        return err
    }
}
```

### import 分组
```go
import (
    // 标准库（第一组）
    "fmt"
    "net/http"
    "strings"

    // 第三方库（第二组，空行分隔）
    "github.com/gin-gonic/gin"
    "github.com/spf13/cobra"

    // 本项目（第三组，空行分隔）
    "myproject/internal/config"
    "myproject/internal/handler"
)
```

### 行长度
```go
// 建议每行不超过 80-100 字符
// 过长时换行

// ✅ 函数参数过多时换行
func NewServer(
    host string,
    port int,
    timeout time.Duration,
    logger *log.Logger,
) *Server {
    // ...
}

// ✅ 链式调用换行
result := db.
    Where("name = ?", name).
    Order("created_at DESC").
    Limit(10).
    Find(&users)
```

## 3. 错误处理

### 立即处理错误
```go
// ✅ 正确：检查并处理错误
file, err := os.Open("config.json")
if err != nil {
    return fmt.Errorf("打开配置文件失败: %w", err)
}
defer file.Close()

// ❌ 错误：忽略错误
file, _ := os.Open("config.json")  // 危险！
```

### 错误信息格式
```go
// ✅ 正确：小写开头，不带标点
return errors.New("connection refused")
return fmt.Errorf("parse config: %w", err)

// ❌ 错误
return errors.New("Connection refused.")  // 不要大写和句号
return fmt.Errorf("Error: %w", err)        // 不要加 "Error:"
```

### 错误包装（Go 1.13+）
```go
// 使用 %w 包装错误，保留错误链
if err != nil {
    return fmt.Errorf("read user %d: %w", userID, err)
}

// 调用方可以用 errors.Is / errors.As 检查
if errors.Is(err, os.ErrNotExist) {
    // 文件不存在
}
```

### 不要用 panic 做错误处理
```go
// ✅ 正确：返回 error
func ParseConfig(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err  // 返回错误，让调用方决定如何处理
    }
    // ...
}

// ❌ 错误：不要 panic
func ParseConfig(path string) *Config {
    data, err := os.ReadFile(path)
    if err != nil {
        panic(err)  // 太粗暴！
    }
    // ...
}
```

## 4. 注释规范

### 导出的必须有注释
```go
// User 表示系统用户。
// 包含用户的基本信息和认证数据。
type User struct {
    ID       int64
    Username string
    Email    string
}

// NewUser 创建一个新用户。
// name 不能为空，否则返回错误。
func NewUser(name string) (*User, error) {
    // ...
}

// MaxRetryCount 是请求的最大重试次数。
const MaxRetryCount = 3
```

### 注释以名称开头
```go
// ✅ 正确：以名称开头
// Server 是 HTTP 服务器的封装。
type Server struct {}

// Run 启动服务器。
func (s *Server) Run() error {}

// ❌ 错误
// 这是一个服务器结构体
type Server struct {}

// 这个函数启动服务器
func (s *Server) Run() error {}
```

### TODO 注释格式
```go
// TODO: 实现缓存逻辑
// TODO(username): 优化查询性能
// FIXME: 修复并发问题
```

## 5. 项目结构

### 标准布局
```
myproject/
├── cmd/                    # 主程序入口
│   └── myapp/
│       └── main.go
├── internal/               # 私有代码（其他项目不能导入）
│   ├── config/
│   ├── handler/
│   └── service/
├── pkg/                    # 公共代码（其他项目可导入）
│   └── utils/
├── api/                    # API 定义（OpenAPI, protobuf）
├── configs/                # 配置文件
├── scripts/                # 脚本
├── test/                   # 额外测试数据
├── go.mod
├── go.sum
└── README.md
```

### internal 的作用
```go
// internal/ 下的包只能被同项目的代码导入
// 其他项目导入会编译报错

myproject/
├── internal/
│   └── secret/            # 只有 myproject 能用
└── pkg/
    └── public/            # 任何项目都能用
```

## 6. 常用工具

### 必备工具
```bash
# 格式化代码
go fmt ./...

# 静态检查（发现潜在 bug）
go vet ./...

# 自动管理 import
goimports -w .

# 代码规范检查
golangci-lint run
```

### IDE 配置（VS Code）
```json
// settings.json
{
    "go.formatTool": "goimports",
    "go.lintTool": "golangci-lint",
    "editor.formatOnSave": true,
    "[go]": {
        "editor.defaultFormatter": "golang.go"
    }
}
```

### 安装 golangci-lint
```bash
# macOS
brew install golangci-lint

# Linux
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin

# 使用
golangci-lint run
```

## 7. 常见错误

### 未使用的变量
```go
// ❌ 编译错误：x declared but not used
func main() {
    x := 1
}

// ✅ 如果确实不需要，用 _
func main() {
    _ = someFunc()  // 明确表示忽略返回值
}
```

### 未使用的 import
```go
// ❌ 编译错误
import (
    "fmt"      // 没用到
    "net/http"
)

// ✅ 使用 goimports 自动清理
```

### 循环变量陷阱（Go 1.21 前）
```go
// ❌ 错误：所有 goroutine 共享同一个 i
for i := 0; i < 10; i++ {
    go func() {
        fmt.Println(i)  // 可能都打印 10
    }()
}

// ✅ 正确：传参捕获
for i := 0; i < 10; i++ {
    go func(n int) {
        fmt.Println(n)
    }(i)
}

// ✅ Go 1.22+ 已修复此问题
```

### defer 在循环中
```go
// ❌ 危险：资源泄漏
for _, file := range files {
    f, _ := os.Open(file)
    defer f.Close()  // 循环结束后才关闭！
}

// ✅ 正确：用函数包装
for _, file := range files {
    func() {
        f, _ := os.Open(file)
        defer f.Close()
        // 处理文件
    }()  // 每次迭代结束就关闭
}
```

## 8. 速查表

| 场景 | 规范 |
|------|------|
| 包名 | 小写单词，不用下划线 |
| 导出 | 首字母大写 |
| 私有 | 首字母小写 |
| 接口 | 动词+er (Reader) |
| 错误 | 小写开头，无句号 |
| 注释 | 以名称开头 |
| 格式化 | 必须用 gofmt |
| 错误处理 | 立即检查，不要忽略 |

## 参考资料

- [Effective Go](https://golang.org/doc/effective_go) - 官方指南
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) - 代码评审要点
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) - Uber 编码规范
- [Google Go Style Guide](https://google.github.io/styleguide/go/) - Google 编码规范
