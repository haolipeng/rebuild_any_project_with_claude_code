package generator

// MiniCLITemplate mini-cli 项目模板
var MiniCLITemplate = ProjectTemplate{
	ID:            "mini-cli",
	Name:          "Mini CLI",
	Description:   "简化版 CLI 框架，类似 Cobra",
	RequiredTechs: []string{"command", "flag"},
	Directories: []string{
		"cmd/example",
		"internal/cli",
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
			Path: "cli.go",
			Template: `package {{.PackageName}}

import (
	"fmt"
	"os"
	"strings"
)

// Command 命令定义
type Command struct {
	// 命令名称
	Name string
	// 简短描述
	Short string
	// 详细描述
	Long string
	// 使用示例
	Example string
	// 子命令
	commands []*Command
	// 父命令
	parent *Command
	// 标志集合
	flags *FlagSet
	// 执行函数
	Run func(cmd *Command, args []string)
	// 持久化标志（会传递给子命令）
	persistentFlags *FlagSet
}

// NewCommand 创建新命令
func NewCommand(name, short string) *Command {
	return &Command{
		Name:            name,
		Short:           short,
		commands:        make([]*Command, 0),
		flags:           NewFlagSet(),
		persistentFlags: NewFlagSet(),
	}
}

// AddCommand 添加子命令
func (c *Command) AddCommand(cmds ...*Command) {
	for _, cmd := range cmds {
		cmd.parent = c
		c.commands = append(c.commands, cmd)
	}
}

// Flags 获取命令标志
func (c *Command) Flags() *FlagSet {
	return c.flags
}

// PersistentFlags 获取持久化标志
func (c *Command) PersistentFlags() *FlagSet {
	return c.persistentFlags
}

// Execute 执行命令
func (c *Command) Execute() error {
	return c.ExecuteWithArgs(os.Args[1:])
}

// ExecuteWithArgs 使用指定参数执行
func (c *Command) ExecuteWithArgs(args []string) error {
	// 合并持久化标志
	c.mergePersistentFlags()

	// 解析参数
	cmd, flags, remainingArgs := c.findCommand(args)

	// 解析标志
	if err := cmd.flags.Parse(flags); err != nil {
		return err
	}

	// 执行命令
	if cmd.Run != nil {
		cmd.Run(cmd, remainingArgs)
	} else {
		cmd.Help()
	}

	return nil
}

// findCommand 查找要执行的命令
func (c *Command) findCommand(args []string) (*Command, []string, []string) {
	if len(args) == 0 {
		return c, nil, nil
	}

	// 分离标志和参数
	var flags, remaining []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
		} else {
			remaining = append(remaining, arg)
		}
	}

	// 查找子命令
	if len(remaining) > 0 {
		for _, cmd := range c.commands {
			if cmd.Name == remaining[0] {
				subCmd, subFlags, subRemaining := cmd.findCommand(remaining[1:])
				return subCmd, append(flags, subFlags...), subRemaining
			}
		}
	}

	return c, flags, remaining
}

// mergePersistentFlags 合并父命令的持久化标志
func (c *Command) mergePersistentFlags() {
	if c.parent != nil {
		c.parent.mergePersistentFlags()
		// 将父命令的持久化标志合并到当前命令
		for name, flag := range c.parent.persistentFlags.flags {
			if _, exists := c.flags.flags[name]; !exists {
				c.flags.flags[name] = flag
			}
		}
	}
	// 合并自己的持久化标志
	for name, flag := range c.persistentFlags.flags {
		if _, exists := c.flags.flags[name]; !exists {
			c.flags.flags[name] = flag
		}
	}
}

// Help 显示帮助信息
func (c *Command) Help() {
	fmt.Println(c.UsageString())
}

// UsageString 生成使用说明
func (c *Command) UsageString() string {
	var b strings.Builder

	// 命令描述
	if c.Long != "" {
		b.WriteString(c.Long + "\n\n")
	} else if c.Short != "" {
		b.WriteString(c.Short + "\n\n")
	}

	// 使用方法
	b.WriteString("Usage:\n")
	b.WriteString(fmt.Sprintf("  %s", c.CommandPath()))
	if len(c.commands) > 0 {
		b.WriteString(" [command]")
	}
	if len(c.flags.flags) > 0 {
		b.WriteString(" [flags]")
	}
	b.WriteString("\n")

	// 示例
	if c.Example != "" {
		b.WriteString("\nExamples:\n")
		b.WriteString("  " + c.Example + "\n")
	}

	// 子命令
	if len(c.commands) > 0 {
		b.WriteString("\nAvailable Commands:\n")
		for _, cmd := range c.commands {
			b.WriteString(fmt.Sprintf("  %-15s %s\n", cmd.Name, cmd.Short))
		}
	}

	// 标志
	if len(c.flags.flags) > 0 {
		b.WriteString("\nFlags:\n")
		b.WriteString(c.flags.FlagUsages())
	}

	return b.String()
}

// CommandPath 获取命令完整路径
func (c *Command) CommandPath() string {
	if c.parent != nil {
		return c.parent.CommandPath() + " " + c.Name
	}
	return c.Name
}
`,
			Desc: "CLI 核心引擎，命令定义和执行",
		},
		{
			Path: "flag.go",
			Template: `package {{.PackageName}}

import (
	"fmt"
	"strconv"
	"strings"
)

// Flag 标志定义
type Flag struct {
	Name      string      // 长名称
	Shorthand string      // 短名称
	Usage     string      // 使用说明
	Value     interface{} // 当前值
	DefValue  string      // 默认值（字符串形式）
	Type      string      // 类型
}

// FlagSet 标志集合
type FlagSet struct {
	flags map[string]*Flag
}

// NewFlagSet 创建标志集合
func NewFlagSet() *FlagSet {
	return &FlagSet{
		flags: make(map[string]*Flag),
	}
}

// StringVar 添加字符串标志
func (f *FlagSet) StringVar(p *string, name, shorthand, value, usage string) {
	*p = value
	f.flags[name] = &Flag{
		Name:      name,
		Shorthand: shorthand,
		Usage:     usage,
		Value:     p,
		DefValue:  value,
		Type:      "string",
	}
	if shorthand != "" {
		f.flags[shorthand] = f.flags[name]
	}
}

// String 添加字符串标志并返回指针
func (f *FlagSet) String(name, shorthand, value, usage string) *string {
	p := new(string)
	f.StringVar(p, name, shorthand, value, usage)
	return p
}

// IntVar 添加整数标志
func (f *FlagSet) IntVar(p *int, name, shorthand string, value int, usage string) {
	*p = value
	f.flags[name] = &Flag{
		Name:      name,
		Shorthand: shorthand,
		Usage:     usage,
		Value:     p,
		DefValue:  strconv.Itoa(value),
		Type:      "int",
	}
	if shorthand != "" {
		f.flags[shorthand] = f.flags[name]
	}
}

// Int 添加整数标志并返回指针
func (f *FlagSet) Int(name, shorthand string, value int, usage string) *int {
	p := new(int)
	f.IntVar(p, name, shorthand, value, usage)
	return p
}

// BoolVar 添加布尔标志
func (f *FlagSet) BoolVar(p *bool, name, shorthand string, value bool, usage string) {
	*p = value
	f.flags[name] = &Flag{
		Name:      name,
		Shorthand: shorthand,
		Usage:     usage,
		Value:     p,
		DefValue:  strconv.FormatBool(value),
		Type:      "bool",
	}
	if shorthand != "" {
		f.flags[shorthand] = f.flags[name]
	}
}

// Bool 添加布尔标志并返回指针
func (f *FlagSet) Bool(name, shorthand string, value bool, usage string) *bool {
	p := new(bool)
	f.BoolVar(p, name, shorthand, value, usage)
	return p
}

// Parse 解析标志参数
func (f *FlagSet) Parse(args []string) error {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		if !strings.HasPrefix(arg, "-") {
			continue
		}

		// 移除前缀
		name := strings.TrimLeft(arg, "-")

		// 处理 --flag=value 形式
		var value string
		if idx := strings.Index(name, "="); idx != -1 {
			value = name[idx+1:]
			name = name[:idx]
		} else if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			// 下一个参数是值
			value = args[i+1]
			i++
		}

		// 查找标志
		flag, ok := f.flags[name]
		if !ok {
			return fmt.Errorf("unknown flag: --%s", name)
		}

		// 设置值
		if err := f.setValue(flag, value); err != nil {
			return fmt.Errorf("invalid value for --%s: %v", name, err)
		}
	}

	return nil
}

// setValue 设置标志值
func (f *FlagSet) setValue(flag *Flag, value string) error {
	switch flag.Type {
	case "string":
		*(flag.Value.(*string)) = value
	case "int":
		v, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		*(flag.Value.(*int)) = v
	case "bool":
		if value == "" {
			*(flag.Value.(*bool)) = true
		} else {
			v, err := strconv.ParseBool(value)
			if err != nil {
				return err
			}
			*(flag.Value.(*bool)) = v
		}
	}
	return nil
}

// GetString 获取字符串值
func (f *FlagSet) GetString(name string) string {
	if flag, ok := f.flags[name]; ok {
		if p, ok := flag.Value.(*string); ok {
			return *p
		}
	}
	return ""
}

// GetInt 获取整数值
func (f *FlagSet) GetInt(name string) int {
	if flag, ok := f.flags[name]; ok {
		if p, ok := flag.Value.(*int); ok {
			return *p
		}
	}
	return 0
}

// GetBool 获取布尔值
func (f *FlagSet) GetBool(name string) bool {
	if flag, ok := f.flags[name]; ok {
		if p, ok := flag.Value.(*bool); ok {
			return *p
		}
	}
	return false
}

// FlagUsages 生成标志使用说明
func (f *FlagSet) FlagUsages() string {
	var b strings.Builder
	seen := make(map[string]bool)

	for _, flag := range f.flags {
		if seen[flag.Name] {
			continue
		}
		seen[flag.Name] = true

		// 格式: -s, --string string   描述 (default "value")
		line := "  "
		if flag.Shorthand != "" {
			line += fmt.Sprintf("-%s, ", flag.Shorthand)
		} else {
			line += "    "
		}
		line += fmt.Sprintf("--%-12s", flag.Name)
		line += fmt.Sprintf(" %-8s", flag.Type)
		line += flag.Usage
		if flag.DefValue != "" && flag.DefValue != "false" {
			line += fmt.Sprintf(" (default %q)", flag.DefValue)
		}
		b.WriteString(line + "\n")
	}

	return b.String()
}
`,
			Desc: "标志解析器实现",
		},
		{
			Path: "cmd/example/main.go",
			Template: `package main

import (
	"fmt"
	"os"

	"{{.ProjectName}}"
)

func main() {
	// 创建根命令
	rootCmd := {{.PackageName}}.NewCommand("myapp", "A sample CLI application")
	rootCmd.Long = "MyApp is a sample CLI application built with Mini CLI framework.\nIt demonstrates command and flag handling."

	// 全局标志
	verbose := rootCmd.PersistentFlags().Bool("verbose", "v", false, "Enable verbose output")

	// 子命令: hello
	helloCmd := {{.PackageName}}.NewCommand("hello", "Say hello to someone")
	helloCmd.Example = "myapp hello --name World"
	name := helloCmd.Flags().String("name", "n", "World", "Name to greet")
	helloCmd.Run = func(cmd *{{.PackageName}}.Command, args []string) {
		if *verbose {
			fmt.Println("[DEBUG] Running hello command")
		}
		fmt.Printf("Hello, %s!\n", *name)
	}

	// 子命令: version
	versionCmd := {{.PackageName}}.NewCommand("version", "Print version information")
	versionCmd.Run = func(cmd *{{.PackageName}}.Command, args []string) {
		fmt.Println("MyApp v1.0.0")
	}

	// 子命令: config (带子命令)
	configCmd := {{.PackageName}}.NewCommand("config", "Manage configuration")

	configGetCmd := {{.PackageName}}.NewCommand("get", "Get a config value")
	configGetCmd.Run = func(cmd *{{.PackageName}}.Command, args []string) {
		if len(args) > 0 {
			fmt.Printf("Config[%s] = <value>\n", args[0])
		} else {
			fmt.Println("Usage: myapp config get <key>")
		}
	}

	configSetCmd := {{.PackageName}}.NewCommand("set", "Set a config value")
	configSetCmd.Run = func(cmd *{{.PackageName}}.Command, args []string) {
		if len(args) >= 2 {
			fmt.Printf("Set config[%s] = %s\n", args[0], args[1])
		} else {
			fmt.Println("Usage: myapp config set <key> <value>")
		}
	}

	configCmd.AddCommand(configGetCmd, configSetCmd)

	// 添加子命令到根命令
	rootCmd.AddCommand(helloCmd, versionCmd, configCmd)

	// 执行
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`,
			Desc: "使用示例",
		},
		{
			Path: "README.md",
			Template: `# {{.ProjectName}}

简化版 CLI 框架，用于学习命令行工具开发。

## 学习要点

- **命令结构**: 主命令和子命令
- **标志解析**: 支持长短标志、多种类型
- **持久化标志**: 传递给子命令的全局配置

## 使用方法

` + "```go" + `
package main

import "{{.ProjectName}}"

func main() {
    root := {{.PackageName}}.NewCommand("app", "My CLI app")

    // 添加标志
    name := root.Flags().String("name", "n", "World", "Name to greet")

    // 设置执行函数
    root.Run = func(cmd *{{.PackageName}}.Command, args []string) {
        println("Hello,", *name)
    }

    root.Execute()
}
` + "```" + `

## 功能特性

- [x] 命令和子命令
- [x] 标志解析 (string/int/bool)
- [x] 持久化标志
- [x] 自动帮助生成
- [ ] 命令别名 (待实现)
- [ ] 自动补全 (待实现)

## 运行示例

` + "```bash" + `
cd cmd/example
go run main.go --help
go run main.go hello --name Go
go run main.go config get key
` + "```" + `

## 扩展练习

1. 实现命令别名
2. 添加环境变量支持
3. 实现配置文件加载

## 参考资料

- [Cobra](https://github.com/spf13/cobra)
- [urfave/cli](https://github.com/urfave/cli)
`,
			Desc: "项目说明文档",
		},
	},
}
