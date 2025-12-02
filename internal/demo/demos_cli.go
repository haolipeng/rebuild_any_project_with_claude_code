package demo

// CLI 工具相关 Demo 定义

// CommandParsingDemo 命令解析 Demo
var CommandParsingDemo = Demo{
	ID:           "command-parsing",
	Title:        "命令解析: 从零实现 CLI 框架",
	Goal:         "理解 CLI 框架的原理，实现一个支持子命令和参数的 CLI 解析器",
	EstimatedMin: 25,
	TechID:       "command-parsing",
	Steps: []DemoStep{
		{
			Order:       1,
			Title:       "理解 CLI 结构",
			Explanation: "一个典型的 CLI 程序包含：程序名、子命令、标志（flags）、参数。",
			Code: `// CLI 结构示例
// git commit -m "message" --amend file1.txt file2.txt
// │   │       │            │      └─ 位置参数 (args)
// │   │       │            └─ 布尔标志 (bool flag)
// │   │       └─ 带值标志 (string flag)
// │   └─ 子命令 (subcommand)
// └─ 程序名

// 我们要实现的目标:
// app server start --port 8080 --debug
// app db migrate --env production`,
			Expected: "理解 CLI 程序的结构组成",
			Tips:     []string{"子命令可以嵌套", "标志可以是短格式 -p 或长格式 --port"},
		},
		{
			Order:       2,
			Title:       "定义核心数据结构",
			Explanation: "定义 Command 和 Flag 结构来表示 CLI 的元素。",
			Code: `package main

import (
    "fmt"
    "os"
    "strings"
)

// Flag 命令行标志
type Flag struct {
    Name      string      // 长名称 --port
    Short     string      // 短名称 -p
    Usage     string      // 帮助信息
    Value     interface{} // 默认值
    Required  bool        // 是否必需
}

// Command 命令
type Command struct {
    Name        string              // 命令名
    Usage       string              // 用法说明
    Description string              // 详细描述
    Flags       []Flag              // 命令的标志
    Subcommands []*Command          // 子命令
    Run         func(args []string) // 执行函数

    // 解析后的值
    flagValues map[string]interface{}
    parent     *Command
}

func NewCommand(name string) *Command {
    return &Command{
        Name:       name,
        flagValues: make(map[string]interface{}),
    }
}`,
			Expected: "创建基础数据结构",
			Tips:     []string{"Command 可以有子命令形成树结构", "flagValues 存储解析后的值"},
		},
		{
			Order:       3,
			Title:       "实现标志解析",
			Explanation: "解析命令行参数中的标志。",
			Code: `func (c *Command) parseFlags(args []string) ([]string, error) {
    remaining := []string{}
    i := 0

    for i < len(args) {
        arg := args[i]

        if strings.HasPrefix(arg, "--") {
            // 长标志 --name 或 --name=value
            name := arg[2:]
            var value string

            if idx := strings.Index(name, "="); idx != -1 {
                value = name[idx+1:]
                name = name[:idx]
            } else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
                i++
                value = args[i]
            } else {
                value = "true" // 布尔标志
            }

            c.flagValues[name] = value

        } else if strings.HasPrefix(arg, "-") && len(arg) == 2 {
            // 短标志 -p value
            short := arg[1:2]
            // 查找对应的长名称
            for _, f := range c.Flags {
                if f.Short == short {
                    if i+1 < len(args) {
                        i++
                        c.flagValues[f.Name] = args[i]
                    } else {
                        c.flagValues[f.Name] = "true"
                    }
                    break
                }
            }
        } else {
            remaining = append(remaining, arg)
        }
        i++
    }

    return remaining, nil
}

// GetString 获取字符串标志值
func (c *Command) GetString(name string) string {
    if v, ok := c.flagValues[name]; ok {
        return fmt.Sprintf("%v", v)
    }
    // 返回默认值
    for _, f := range c.Flags {
        if f.Name == name {
            return fmt.Sprintf("%v", f.Value)
        }
    }
    return ""
}

// GetBool 获取布尔标志值
func (c *Command) GetBool(name string) bool {
    if v, ok := c.flagValues[name]; ok {
        return v == "true" || v == true
    }
    return false
}`,
			Expected: "可以解析 --flag value 和 -f value 格式",
			Tips:     []string{"支持 --flag=value 格式", "布尔标志不需要值"},
		},
		{
			Order:       4,
			Title:       "实现子命令匹配",
			Explanation: "根据参数匹配子命令，支持嵌套子命令。",
			Code: `func (c *Command) findSubcommand(name string) *Command {
    for _, sub := range c.Subcommands {
        if sub.Name == name {
            return sub
        }
    }
    return nil
}

func (c *Command) Execute(args []string) error {
    // 如果没有参数，运行当前命令
    if len(args) == 0 {
        if c.Run != nil {
            c.Run([]string{})
        } else {
            c.printHelp()
        }
        return nil
    }

    // 检查第一个参数是否是子命令
    if sub := c.findSubcommand(args[0]); sub != nil {
        sub.parent = c
        return sub.Execute(args[1:])
    }

    // 解析标志
    remaining, err := c.parseFlags(args)
    if err != nil {
        return err
    }

    // 检查是否请求帮助
    if c.GetBool("help") {
        c.printHelp()
        return nil
    }

    // 运行命令
    if c.Run != nil {
        c.Run(remaining)
    }

    return nil
}

// AddCommand 添加子命令
func (c *Command) AddCommand(sub *Command) {
    c.Subcommands = append(c.Subcommands, sub)
}`,
			Expected: "支持 app cmd subcmd --flag 格式",
			Tips:     []string{"递归执行子命令", "子命令可以继承父命令的标志"},
		},
		{
			Order:       5,
			Title:       "生成帮助信息",
			Explanation: "自动生成格式化的帮助信息。",
			Code: `func (c *Command) printHelp() {
    // 构建完整命令路径
    path := c.Name
    for p := c.parent; p != nil; p = p.parent {
        path = p.Name + " " + path
    }

    fmt.Printf("Usage: %s [command] [flags]\n\n", path)

    if c.Description != "" {
        fmt.Println(c.Description)
        fmt.Println()
    }

    if len(c.Subcommands) > 0 {
        fmt.Println("Available Commands:")
        for _, sub := range c.Subcommands {
            fmt.Printf("  %-12s %s\n", sub.Name, sub.Usage)
        }
        fmt.Println()
    }

    if len(c.Flags) > 0 {
        fmt.Println("Flags:")
        for _, f := range c.Flags {
            short := ""
            if f.Short != "" {
                short = "-" + f.Short + ", "
            }
            fmt.Printf("  %s--%-10s %s\n", short, f.Name, f.Usage)
        }
    }
}

// 完整示例
func main() {
    root := NewCommand("app")
    root.Description = "My CLI Application"

    // 添加 serve 子命令
    serve := NewCommand("serve")
    serve.Usage = "Start the server"
    serve.Flags = []Flag{
        {Name: "port", Short: "p", Usage: "Server port", Value: "8080"},
        {Name: "debug", Short: "d", Usage: "Enable debug mode"},
    }
    serve.Run = func(args []string) {
        port := serve.GetString("port")
        debug := serve.GetBool("debug")
        fmt.Printf("Starting server on port %s (debug=%v)\n", port, debug)
    }

    root.AddCommand(serve)
    root.Execute(os.Args[1:])
}`,
			RunCommand: "go run main.go serve --port 3000 --debug",
			Expected:   "显示 'Starting server on port 3000 (debug=true)'",
			Tips:       []string{"帮助信息应该清晰易读", "可以用 --help 查看帮助"},
		},
	},
	FinalCode: `package main

import (
    "fmt"
    "os"
    "strings"
)

type Flag struct {
    Name  string
    Short string
    Usage string
    Value interface{}
}

type Command struct {
    Name        string
    Usage       string
    Description string
    Flags       []Flag
    Subcommands []*Command
    Run         func(args []string)
    flagValues  map[string]interface{}
    parent      *Command
}

func NewCommand(name string) *Command {
    return &Command{Name: name, flagValues: make(map[string]interface{})}
}

func (c *Command) AddCommand(sub *Command) { c.Subcommands = append(c.Subcommands, sub) }
func (c *Command) GetString(name string) string {
    if v, ok := c.flagValues[name]; ok { return fmt.Sprintf("%v", v) }
    for _, f := range c.Flags { if f.Name == name { return fmt.Sprintf("%v", f.Value) } }
    return ""
}
func (c *Command) GetBool(name string) bool {
    if v, ok := c.flagValues[name]; ok { return v == "true" }
    return false
}

func (c *Command) parseFlags(args []string) []string {
    remaining := []string{}
    for i := 0; i < len(args); i++ {
        if strings.HasPrefix(args[i], "--") {
            name := args[i][2:]
            if idx := strings.Index(name, "="); idx != -1 {
                c.flagValues[name[:idx]] = name[idx+1:]
            } else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
                i++; c.flagValues[name] = args[i]
            } else {
                c.flagValues[name] = "true"
            }
        } else if strings.HasPrefix(args[i], "-") {
            for _, f := range c.Flags {
                if f.Short == args[i][1:2] {
                    if i+1 < len(args) { i++; c.flagValues[f.Name] = args[i] }
                }
            }
        } else {
            remaining = append(remaining, args[i])
        }
    }
    return remaining
}

func (c *Command) Execute(args []string) {
    if len(args) > 0 {
        for _, sub := range c.Subcommands {
            if sub.Name == args[0] { sub.parent = c; sub.Execute(args[1:]); return }
        }
    }
    remaining := c.parseFlags(args)
    if c.Run != nil { c.Run(remaining) }
}

func main() {
    root := NewCommand("myapp")
    serve := NewCommand("serve")
    serve.Usage = "Start server"
    serve.Flags = []Flag{{Name: "port", Short: "p", Value: "8080"}, {Name: "debug", Short: "d"}}
    serve.Run = func(args []string) {
        fmt.Printf("Server on :%s (debug=%v)\n", serve.GetString("port"), serve.GetBool("debug"))
    }
    root.AddCommand(serve)
    root.Execute(os.Args[1:])
}`,
	Exercises: []Exercise{
		{
			Question: "如何支持标志的类型验证（如 --port 必须是数字）？",
			Hints:    []string{"在 Flag 中添加 Type 字段", "解析时进行类型转换和验证"},
			Answer:   "添加 Type 字段（string/int/bool），在 parseFlags 时用 strconv 转换并验证",
		},
		{
			Question: "如何实现标志的环境变量支持（如 --port 可以从 APP_PORT 读取）？",
			Hints:    []string{"添加 EnvVar 字段", "优先级: 命令行 > 环境变量 > 默认值"},
			Answer:   "在 GetString 等方法中先检查 flagValues，再检查 os.Getenv(f.EnvVar)，最后返回默认值",
		},
	},
}

// FlagHandlingDemo 标志处理 Demo
var FlagHandlingDemo = Demo{
	ID:            "flag-handling",
	Title:         "标志处理: 高级 CLI 特性",
	Goal:          "实现更丰富的标志处理功能，包括类型、验证、环境变量支持",
	EstimatedMin:  20,
	TechID:        "flag-handling",
	Prerequisites: []string{"command-parsing"},
	Steps: []DemoStep{
		{
			Order:       1,
			Title:       "类型化标志",
			Explanation: "支持不同类型的标志：字符串、整数、布尔、字符串数组等。",
			Code: `type FlagType int

const (
    TypeString FlagType = iota
    TypeInt
    TypeBool
    TypeStringSlice
)

type Flag struct {
    Name    string
    Short   string
    Usage   string
    Type    FlagType
    Value   interface{}
    EnvVar  string // 环境变量名
}

func (c *Command) GetInt(name string) int {
    if v, ok := c.flagValues[name]; ok {
        switch val := v.(type) {
        case int:
            return val
        case string:
            i, _ := strconv.Atoi(val)
            return i
        }
    }
    for _, f := range c.Flags {
        if f.Name == name {
            if i, ok := f.Value.(int); ok {
                return i
            }
        }
    }
    return 0
}

func (c *Command) GetStringSlice(name string) []string {
    if v, ok := c.flagValues[name]; ok {
        if s, ok := v.([]string); ok {
            return s
        }
        if s, ok := v.(string); ok {
            return strings.Split(s, ",")
        }
    }
    return []string{}
}`,
			Expected: "支持获取不同类型的标志值",
			Tips:     []string{"StringSlice 支持 --tag=a,b,c 格式", "也可以多次指定 --tag a --tag b"},
		},
		{
			Order:       2,
			Title:       "环境变量支持",
			Explanation: "标志可以从环境变量读取默认值。",
			Code: `func (c *Command) resolveValue(f Flag) interface{} {
    // 1. 命令行参数优先
    if v, ok := c.flagValues[f.Name]; ok {
        return v
    }

    // 2. 环境变量次之
    if f.EnvVar != "" {
        if env := os.Getenv(f.EnvVar); env != "" {
            return env
        }
    }

    // 3. 默认值
    return f.Value
}

// 使用示例
serve.Flags = []Flag{
    {
        Name:   "port",
        Short:  "p",
        Usage:  "Server port",
        Type:   TypeInt,
        Value:  8080,
        EnvVar: "APP_PORT", // 可从 APP_PORT 环境变量读取
    },
}`,
			Expected: "可以通过环境变量设置标志值",
			Tips:     []string{"12-factor app 推荐使用环境变量配置", "优先级顺序很重要"},
		},
		{
			Order:       3,
			Title:       "标志验证",
			Explanation: "添加标志值的验证功能。",
			Code: `type Flag struct {
    Name      string
    Type      FlagType
    Value     interface{}
    Required  bool
    Validator func(interface{}) error
}

func (c *Command) validateFlags() error {
    for _, f := range c.Flags {
        value := c.resolveValue(f)

        // 检查必需标志
        if f.Required && value == nil {
            return fmt.Errorf("flag --%s is required", f.Name)
        }

        // 运行自定义验证器
        if f.Validator != nil && value != nil {
            if err := f.Validator(value); err != nil {
                return fmt.Errorf("invalid value for --%s: %w", f.Name, err)
            }
        }
    }
    return nil
}

// 使用示例
{
    Name:     "port",
    Type:     TypeInt,
    Required: true,
    Validator: func(v interface{}) error {
        port, _ := v.(int)
        if port < 1 || port > 65535 {
            return fmt.Errorf("port must be 1-65535")
        }
        return nil
    },
}`,
			Expected: "可以验证标志值的有效性",
			Tips:     []string{"提供清晰的错误信息", "可以有多个验证规则"},
		},
		{
			Order:       4,
			Title:       "持久化标志",
			Explanation: "让子命令继承父命令的标志。",
			Code: `type Command struct {
    // ...
    PersistentFlags []Flag // 会被子命令继承
}

func (c *Command) getAllFlags() []Flag {
    flags := make([]Flag, 0)
    flags = append(flags, c.Flags...)

    // 收集所有父命令的持久化标志
    for p := c.parent; p != nil; p = p.parent {
        flags = append(flags, p.PersistentFlags...)
    }

    return flags
}

// 使用示例
root := NewCommand("app")
root.PersistentFlags = []Flag{
    {Name: "verbose", Short: "v", Type: TypeBool, Usage: "Verbose output"},
    {Name: "config", Short: "c", Type: TypeString, Usage: "Config file"},
}

// 所有子命令都可以使用 --verbose 和 --config`,
			Expected: "子命令可以使用父命令的持久化标志",
			Tips:     []string{"--help 和 --version 通常是持久化标志", "全局配置适合用持久化标志"},
		},
	},
	Exercises: []Exercise{
		{
			Question: "如何实现标志的自动补全？",
			Hints:    []string{"生成 bash/zsh 补全脚本", "Cobra 的 completion 命令"},
			Answer:   "生成 shell 补全脚本，列出所有命令和标志，让 shell 可以 Tab 补全",
		},
	},
}
