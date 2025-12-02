package wizard

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/rebuild-any-project/rebuild/internal/output"
)

// Wizard 交互式向导
type Wizard struct {
	reader *bufio.Reader
}

// New 创建向导
func New() *Wizard {
	return &Wizard{
		reader: bufio.NewReader(os.Stdin),
	}
}

// Ask 询问用户输入
func (w *Wizard) Ask(prompt string, defaultVal string) string {
	if defaultVal != "" {
		fmt.Printf("%s%s%s [%s%s%s]: ",
			output.BrightCyan, prompt, output.Reset,
			output.Dim, defaultVal, output.Reset)
	} else {
		fmt.Printf("%s%s%s: ", output.BrightCyan, prompt, output.Reset)
	}

	input, _ := w.reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" && defaultVal != "" {
		return defaultVal
	}
	return input
}

// AskRequired 询问必填项
func (w *Wizard) AskRequired(prompt string) string {
	for {
		result := w.Ask(prompt, "")
		if result != "" {
			return result
		}
		fmt.Printf("%s此项为必填%s\n", output.BrightRed, output.Reset)
	}
}

// Confirm 确认操作
func (w *Wizard) Confirm(prompt string, defaultYes bool) bool {
	suffix := "[y/N]"
	if defaultYes {
		suffix = "[Y/n]"
	}

	fmt.Printf("%s%s%s %s: ", output.BrightYellow, prompt, output.Reset, suffix)

	input, _ := w.reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input == "" {
		return defaultYes
	}

	return input == "y" || input == "yes" || input == "是"
}

// Option 选项
type Option struct {
	Key   string
	Label string
	Desc  string
}

// Select 单选
func (w *Wizard) Select(prompt string, options []Option) *Option {
	fmt.Printf("\n%s%s%s%s\n\n", output.Bold, output.BrightCyan, prompt, output.Reset)

	for i, opt := range options {
		fmt.Printf("  %s%d%s. %s%s%s\n",
			output.BrightGreen, i+1, output.Reset,
			output.Bold, opt.Label, output.Reset)
		if opt.Desc != "" {
			fmt.Printf("     %s%s%s\n", output.Dim, opt.Desc, output.Reset)
		}
	}

	fmt.Println()

	for {
		fmt.Printf("%s请选择 [1-%d]%s: ", output.BrightCyan, len(options), output.Reset)
		input, _ := w.reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if num, err := strconv.Atoi(input); err == nil && num >= 1 && num <= len(options) {
			return &options[num-1]
		}

		fmt.Printf("%s请输入有效的数字%s\n", output.BrightRed, output.Reset)
	}
}

// MultiSelect 多选
func (w *Wizard) MultiSelect(prompt string, options []Option) []Option {
	fmt.Printf("\n%s%s%s%s\n", output.Bold, output.BrightCyan, prompt, output.Reset)
	fmt.Printf("%s(输入数字选择，多个用逗号分隔，如: 1,3,5)%s\n\n", output.Dim, output.Reset)

	for i, opt := range options {
		fmt.Printf("  %s%d%s. %s%s%s\n",
			output.BrightGreen, i+1, output.Reset,
			output.Bold, opt.Label, output.Reset)
		if opt.Desc != "" {
			fmt.Printf("     %s%s%s\n", output.Dim, opt.Desc, output.Reset)
		}
	}

	fmt.Println()

	for {
		fmt.Printf("%s请选择%s: ", output.BrightCyan, output.Reset)
		input, _ := w.reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			return nil
		}

		var selected []Option
		parts := strings.Split(input, ",")
		valid := true

		for _, part := range parts {
			part = strings.TrimSpace(part)
			if num, err := strconv.Atoi(part); err == nil && num >= 1 && num <= len(options) {
				selected = append(selected, options[num-1])
			} else {
				valid = false
				break
			}
		}

		if valid && len(selected) > 0 {
			return selected
		}

		fmt.Printf("%s请输入有效的数字%s\n", output.BrightRed, output.Reset)
	}
}

// PrintHeader 打印标题
func (w *Wizard) PrintHeader(title string) {
	fmt.Println()
	fmt.Printf("%s%s╭─────────────────────────────────────────╮%s\n",
		output.Bold, output.BrightCyan, output.Reset)
	fmt.Printf("%s%s│  %s%-37s%s%s│%s\n",
		output.Bold, output.BrightCyan, output.BrightWhite, title,
		output.BrightCyan, output.Bold, output.Reset)
	fmt.Printf("%s%s╰─────────────────────────────────────────╯%s\n",
		output.Bold, output.BrightCyan, output.Reset)
	fmt.Println()
}

// PrintStep 打印步骤
func (w *Wizard) PrintStep(step, total int, title string) {
	fmt.Printf("\n%s[%d/%d]%s %s%s%s\n\n",
		output.BrightBlue, step, total, output.Reset,
		output.Bold, title, output.Reset)
}

// PrintSuccess 打印成功消息
func (w *Wizard) PrintSuccess(msg string) {
	fmt.Printf("\n%s✓ %s%s\n", output.BrightGreen, msg, output.Reset)
}

// PrintError 打印错误消息
func (w *Wizard) PrintError(msg string) {
	fmt.Printf("\n%s✗ %s%s\n", output.BrightRed, msg, output.Reset)
}

// PrintInfo 打印信息
func (w *Wizard) PrintInfo(msg string) {
	fmt.Printf("%sℹ %s%s\n", output.BrightBlue, msg, output.Reset)
}

// PrintSeparator 打印分隔线
func (w *Wizard) PrintSeparator() {
	fmt.Printf("%s─────────────────────────────────────────%s\n",
		output.Dim, output.Reset)
}

// Spinner 简单的加载动画
func (w *Wizard) Spinner(msg string, done <-chan bool) {
	chars := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	i := 0

	for {
		select {
		case <-done:
			fmt.Print("\r\033[K")
			return
		default:
			fmt.Printf("\r%s%s%s %s",
				output.BrightCyan, chars[i%len(chars)], output.Reset, msg)
			i++
		}
	}
}
