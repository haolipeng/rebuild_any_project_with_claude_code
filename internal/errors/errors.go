package errors

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rebuild-any-project/rebuild/internal/output"
)

// ErrorType 错误类型
type ErrorType int

const (
	ErrUnknown ErrorType = iota
	ErrPathNotFound
	ErrPathNotDirectory
	ErrPermissionDenied
	ErrNetworkFailed
	ErrGitCloneFailed
	ErrInvalidURL
	ErrLanguageNotSupported
	ErrDemoNotFound
	ErrPrerequisiteNotMet
	ErrTemplateNotFound
	ErrConfigInvalid
	ErrDependencyMissing
)

// AppError 应用错误
type AppError struct {
	Type       ErrorType
	Message    string
	Cause      error
	Suggestion string
	Command    string
}

// Error 实现 error 接口
func (e *AppError) Error() string {
	return e.Message
}

// Unwrap 返回原因错误
func (e *AppError) Unwrap() error {
	return e.Cause
}

// New 创建新错误
func New(errType ErrorType, message string) *AppError {
	err := &AppError{
		Type:    errType,
		Message: message,
	}
	err.Suggestion = getSuggestion(errType, message)
	return err
}

// Wrap 包装错误
func Wrap(cause error, errType ErrorType, message string) *AppError {
	err := &AppError{
		Type:    errType,
		Message: message,
		Cause:   cause,
	}
	err.Suggestion = getSuggestion(errType, message)
	return err
}

// WithSuggestion 添加建议
func (e *AppError) WithSuggestion(suggestion string) *AppError {
	e.Suggestion = suggestion
	return e
}

// WithCommand 添加修复命令
func (e *AppError) WithCommand(command string) *AppError {
	e.Command = command
	return e
}

// getSuggestion 获取错误建议
func getSuggestion(errType ErrorType, message string) string {
	switch errType {
	case ErrPathNotFound:
		return "请检查路径是否正确，或使用绝对路径"
	case ErrPathNotDirectory:
		return "请提供一个目录路径，而不是文件路径"
	case ErrPermissionDenied:
		return "请检查目录权限，或使用 sudo 运行"
	case ErrNetworkFailed:
		return "请检查网络连接，或稍后重试"
	case ErrGitCloneFailed:
		return "请确认 Git 已安装且仓库地址正确"
	case ErrInvalidURL:
		return "请提供有效的 GitHub URL，如: https://github.com/user/repo"
	case ErrLanguageNotSupported:
		return "目前支持的语言: go, python, javascript, java, rust"
	case ErrDemoNotFound:
		return "使用 'rebuild demo list' 查看可用的 Demo"
	case ErrPrerequisiteNotMet:
		return "请先完成前置 Demo 学习"
	case ErrTemplateNotFound:
		return "使用 'rebuild generate list' 查看可用模板"
	case ErrConfigInvalid:
		return "请检查配置文件格式，或删除配置文件重新生成"
	case ErrDependencyMissing:
		return "请确保已安装所有必要的依赖"
	default:
		return ""
	}
}

// Print 打印错误
func (e *AppError) Print() {
	fmt.Println()

	// 错误图标和消息
	fmt.Printf("  %s%s 错误%s\n", output.BrightRed, "✗", output.Reset)
	fmt.Printf("  %s\n", e.Message)

	// 原因
	if e.Cause != nil {
		fmt.Printf("\n  %s原因:%s %s\n", output.Dim, output.Reset, e.Cause.Error())
	}

	// 建议
	if e.Suggestion != "" {
		fmt.Printf("\n  %s💡 建议:%s %s\n", output.BrightYellow, output.Reset, e.Suggestion)
	}

	// 修复命令
	if e.Command != "" {
		fmt.Printf("\n  %s运行以下命令修复:%s\n", output.Dim, output.Reset)
		fmt.Printf("    %s%s%s\n", output.BrightCyan, e.Command, output.Reset)
	}

	fmt.Println()
}

// PrintAndExit 打印错误并退出
func (e *AppError) PrintAndExit(code int) {
	e.Print()
	os.Exit(code)
}

// HandlePathError 处理路径错误
func HandlePathError(path string, err error) *AppError {
	if os.IsNotExist(err) {
		appErr := New(ErrPathNotFound, fmt.Sprintf("路径不存在: %s", path))

		// 检查是否是拼写错误
		suggestions := findSimilarPaths(path)
		if len(suggestions) > 0 {
			appErr.Suggestion = fmt.Sprintf("你是不是要找: %s", strings.Join(suggestions, ", "))
		}

		return appErr
	}

	if os.IsPermission(err) {
		return New(ErrPermissionDenied, fmt.Sprintf("没有权限访问: %s", path))
	}

	return Wrap(err, ErrUnknown, fmt.Sprintf("无法访问路径: %s", path))
}

// HandleNetworkError 处理网络错误
func HandleNetworkError(url string, err error) *AppError {
	errMsg := err.Error()

	if strings.Contains(errMsg, "no such host") {
		return New(ErrNetworkFailed, "无法解析主机名，请检查网络连接").
			WithSuggestion("尝试: ping github.com 检查网络")
	}

	if strings.Contains(errMsg, "connection refused") {
		return New(ErrNetworkFailed, "连接被拒绝，服务可能不可用").
			WithSuggestion("请稍后重试，或检查防火墙设置")
	}

	if strings.Contains(errMsg, "timeout") {
		return New(ErrNetworkFailed, "连接超时，网络可能不稳定").
			WithSuggestion("请检查网络连接或使用代理")
	}

	return Wrap(err, ErrNetworkFailed, fmt.Sprintf("网络请求失败: %s", url))
}

// HandleGitError 处理 Git 错误
func HandleGitError(url string, err error) *AppError {
	errMsg := err.Error()

	if strings.Contains(errMsg, "repository not found") {
		return New(ErrGitCloneFailed, "仓库不存在或为私有仓库").
			WithSuggestion("请确认仓库地址正确，私有仓库需要配置访问权限")
	}

	if strings.Contains(errMsg, "Authentication failed") {
		return New(ErrGitCloneFailed, "认证失败").
			WithSuggestion("请配置 Git 凭证: git config --global credential.helper store")
	}

	if strings.Contains(errMsg, "not a git repository") {
		return New(ErrGitCloneFailed, "目标不是 Git 仓库")
	}

	return Wrap(err, ErrGitCloneFailed, fmt.Sprintf("Git 克隆失败: %s", url))
}

// HandleDemoError 处理 Demo 错误
func HandleDemoError(demoID string, err error) *AppError {
	errMsg := err.Error()

	if strings.Contains(errMsg, "not found") {
		return New(ErrDemoNotFound, fmt.Sprintf("Demo 不存在: %s", demoID)).
			WithCommand("rebuild demo list")
	}

	if strings.Contains(errMsg, "prerequisite") {
		return New(ErrPrerequisiteNotMet, fmt.Sprintf("未完成前置条件: %s", demoID)).
			WithSuggestion("请先完成前置 Demo")
	}

	return Wrap(err, ErrUnknown, fmt.Sprintf("Demo 错误: %s", demoID))
}

// findSimilarPaths 查找相似路径（简单实现）
func findSimilarPaths(path string) []string {
	var suggestions []string

	dir := filepath.Dir(path)
	base := filepath.Base(path)

	// 检查父目录是否存在
	if _, err := os.Stat(dir); err == nil {
		entries, err := os.ReadDir(dir)
		if err == nil {
			for _, entry := range entries {
				name := entry.Name()
				if isSimilar(base, name) {
					suggestions = append(suggestions, filepath.Join(dir, name))
					if len(suggestions) >= 3 {
						break
					}
				}
			}
		}
	}

	return suggestions
}

// isSimilar 检查字符串相似度
func isSimilar(a, b string) bool {
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	// 简单的相似度检查：包含关系或编辑距离小
	if strings.Contains(b, a) || strings.Contains(a, b) {
		return true
	}

	// 前缀匹配
	if len(a) > 2 && strings.HasPrefix(b, a[:len(a)/2]) {
		return true
	}

	return false
}

// QuickError 快速错误处理工具函数
func QuickError(message string, suggestions ...string) {
	fmt.Printf("\n  %s✗ %s%s\n", output.BrightRed, message, output.Reset)

	if len(suggestions) > 0 {
		fmt.Printf("\n  %s💡 建议:%s\n", output.BrightYellow, output.Reset)
		for _, s := range suggestions {
			fmt.Printf("     • %s\n", s)
		}
	}
	fmt.Println()
}

// MustExist 确保路径存在
func MustExist(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return HandlePathError(path, err)
	}

	if !info.IsDir() {
		return New(ErrPathNotDirectory, fmt.Sprintf("不是目录: %s", path))
	}

	return nil
}

// ValidateURL 验证 URL
func ValidateURL(url string) error {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return New(ErrInvalidURL, "URL 必须以 http:// 或 https:// 开头").
			WithSuggestion("示例: https://github.com/user/repo")
	}

	if strings.Contains(url, "github.com") {
		parts := strings.Split(url, "/")
		if len(parts) < 5 {
			return New(ErrInvalidURL, "GitHub URL 格式不正确").
				WithSuggestion("正确格式: https://github.com/用户名/仓库名")
		}
	}

	return nil
}

// PrintHelp 打印帮助提示
func PrintHelp(command string) {
	fmt.Printf("\n  %s需要帮助?%s\n", output.BrightBlue, output.Reset)
	fmt.Printf("    • 运行 %srebuild %s --help%s 查看详细帮助\n",
		output.BrightCyan, command, output.Reset)
	fmt.Printf("    • 运行 %srebuild wizard%s 启动交互式向导\n",
		output.BrightCyan, output.Reset)
	fmt.Println()
}
