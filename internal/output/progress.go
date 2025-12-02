package output

import (
	"fmt"
	"strings"
	"time"
)

// 颜色代码
const (
	Reset      = "\033[0m"
	Bold       = "\033[1m"
	Dim        = "\033[2m"
	Italic     = "\033[3m"
	Underline  = "\033[4m"

	Black      = "\033[30m"
	Red        = "\033[31m"
	Green      = "\033[32m"
	Yellow     = "\033[33m"
	Blue       = "\033[34m"
	Magenta    = "\033[35m"
	Cyan       = "\033[36m"
	White      = "\033[37m"

	BgBlack    = "\033[40m"
	BgRed      = "\033[41m"
	BgGreen    = "\033[42m"
	BgYellow   = "\033[43m"
	BgBlue     = "\033[44m"
	BgMagenta  = "\033[45m"
	BgCyan     = "\033[46m"
	BgWhite    = "\033[47m"

	// 亮色
	BrightBlack   = "\033[90m"
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"
)

// ProgressBar 进度条
type ProgressBar struct {
	Total     int
	Current   int
	Width     int
	ShowPercent bool
	ShowCount   bool
	FillChar    string
	EmptyChar   string
	LeftCap     string
	RightCap    string
	FillColor   string
	EmptyColor  string
}

// NewProgressBar 创建进度条
func NewProgressBar(total int) *ProgressBar {
	return &ProgressBar{
		Total:       total,
		Current:     0,
		Width:       30,
		ShowPercent: true,
		ShowCount:   true,
		FillChar:    "█",
		EmptyChar:   "░",
		LeftCap:     "",
		RightCap:    "",
		FillColor:   BrightGreen,
		EmptyColor:  Dim,
	}
}

// SetCurrent 设置当前进度
func (p *ProgressBar) SetCurrent(current int) {
	p.Current = current
}

// Increment 增加进度
func (p *ProgressBar) Increment() {
	p.Current++
}

// Render 渲染进度条
func (p *ProgressBar) Render() string {
	if p.Total <= 0 {
		return ""
	}

	percent := float64(p.Current) / float64(p.Total)
	if percent > 1 {
		percent = 1
	}

	filled := int(percent * float64(p.Width))
	empty := p.Width - filled

	var sb strings.Builder

	// 左边界
	sb.WriteString(p.LeftCap)

	// 填充部分
	sb.WriteString(p.FillColor)
	sb.WriteString(strings.Repeat(p.FillChar, filled))
	sb.WriteString(Reset)

	// 空白部分
	sb.WriteString(p.EmptyColor)
	sb.WriteString(strings.Repeat(p.EmptyChar, empty))
	sb.WriteString(Reset)

	// 右边界
	sb.WriteString(p.RightCap)

	// 百分比
	if p.ShowPercent {
		sb.WriteString(fmt.Sprintf(" %3.0f%%", percent*100))
	}

	// 计数
	if p.ShowCount {
		sb.WriteString(fmt.Sprintf(" (%d/%d)", p.Current, p.Total))
	}

	return sb.String()
}

// String 实现 Stringer 接口
func (p *ProgressBar) String() string {
	return p.Render()
}

// StepProgress 步骤进度显示
type StepProgress struct {
	Steps       []string
	CurrentStep int
	Completed   []bool
}

// NewStepProgress 创建步骤进度
func NewStepProgress(steps []string) *StepProgress {
	return &StepProgress{
		Steps:       steps,
		CurrentStep: 0,
		Completed:   make([]bool, len(steps)),
	}
}

// SetCurrent 设置当前步骤
func (s *StepProgress) SetCurrent(step int) {
	s.CurrentStep = step
}

// Complete 标记步骤完成
func (s *StepProgress) Complete(step int) {
	if step >= 0 && step < len(s.Completed) {
		s.Completed[step] = true
	}
}

// Render 渲染步骤进度
func (s *StepProgress) Render() string {
	var sb strings.Builder

	for i, step := range s.Steps {
		var icon, color string

		if s.Completed[i] {
			icon = "✓"
			color = BrightGreen
		} else if i == s.CurrentStep {
			icon = "▶"
			color = BrightCyan
		} else if i < s.CurrentStep {
			icon = "○"
			color = Dim
		} else {
			icon = "○"
			color = Dim
		}

		// 步骤编号和图标
		sb.WriteString(fmt.Sprintf("%s%s %d. %s%s\n", color, icon, i+1, step, Reset))
	}

	return sb.String()
}

// RenderCompact 紧凑渲染（单行）
func (s *StepProgress) RenderCompact() string {
	var sb strings.Builder

	for i := range s.Steps {
		if s.Completed[i] {
			sb.WriteString(BrightGreen + "●" + Reset)
		} else if i == s.CurrentStep {
			sb.WriteString(BrightCyan + "◉" + Reset)
		} else {
			sb.WriteString(Dim + "○" + Reset)
		}

		if i < len(s.Steps)-1 {
			if s.Completed[i] {
				sb.WriteString(BrightGreen + "─" + Reset)
			} else {
				sb.WriteString(Dim + "─" + Reset)
			}
		}
	}

	return sb.String()
}

// LearningProgress 学习总进度
type LearningProgress struct {
	TotalDemos     int
	CompletedDemos int
	TotalTechs     int
	UnlockedTechs  int
	TotalTime      int // 分钟
}

// Render 渲染学习进度
func (l *LearningProgress) Render() string {
	var sb strings.Builder

	// 标题
	sb.WriteString(Bold + BrightCyan + "📊 学习进度总览" + Reset + "\n\n")

	// Demo 进度
	demoBar := NewProgressBar(l.TotalDemos)
	demoBar.Current = l.CompletedDemos
	demoBar.Width = 20
	sb.WriteString(fmt.Sprintf("  Demo 完成度: %s\n", demoBar.Render()))

	// 技术解锁
	techBar := NewProgressBar(l.TotalTechs)
	techBar.Current = l.UnlockedTechs
	techBar.Width = 20
	techBar.FillColor = BrightMagenta
	sb.WriteString(fmt.Sprintf("  技术解锁度: %s\n", techBar.Render()))

	// 学习时间
	sb.WriteString(fmt.Sprintf("  累计学习: %s%d 分钟%s\n", BrightYellow, l.TotalTime, Reset))

	return sb.String()
}

// PrintDivider 打印分隔线
func PrintDivider(char string, width int) {
	fmt.Println(Dim + strings.Repeat(char, width) + Reset)
}

// PrintHeader 打印标题
func PrintHeader(title string) {
	width := len(title) + 4
	fmt.Println()
	fmt.Println(Bold + BrightCyan + "╭" + strings.Repeat("─", width) + "╮" + Reset)
	fmt.Println(Bold + BrightCyan + "│  " + title + "  │" + Reset)
	fmt.Println(Bold + BrightCyan + "╰" + strings.Repeat("─", width) + "╯" + Reset)
	fmt.Println()
}

// PrintSubHeader 打印子标题
func PrintSubHeader(title string) {
	fmt.Println(Bold + BrightYellow + "▸ " + title + Reset)
}

// PrintSuccess 打印成功信息
func PrintSuccess(msg string) {
	fmt.Println(BrightGreen + "✓ " + msg + Reset)
}

// PrintError 打印错误信息
func PrintError(msg string) {
	fmt.Println(BrightRed + "✗ " + msg + Reset)
}

// PrintWarning 打印警告信息
func PrintWarning(msg string) {
	fmt.Println(BrightYellow + "⚠ " + msg + Reset)
}

// PrintInfo 打印信息
func PrintInfo(msg string) {
	fmt.Println(BrightBlue + "ℹ " + msg + Reset)
}

// PrintTip 打印提示
func PrintTip(msg string) {
	fmt.Println(Dim + "💡 " + msg + Reset)
}

// PrintCodeBlock 打印代码块（带边框和高亮）
func PrintCodeBlock(code, language string) {
	lines := strings.Split(code, "\n")
	maxLen := 0
	for _, line := range lines {
		if len(line) > maxLen {
			maxLen = len(line)
		}
	}
	if maxLen < 60 {
		maxLen = 60
	}

	// 顶部边框
	fmt.Printf("%s┌─ %s%s%s %s\n", Dim, Reset, BrightBlue+language+Reset, Dim, strings.Repeat("─", maxLen-len(language)-2)+"┐"+Reset)

	// 代码内容（带高亮）
	highlighted := Highlight(code, language)
	for _, line := range strings.Split(highlighted, "\n") {
		fmt.Printf("%s│%s %s\n", Dim, Reset, line)
	}

	// 底部边框
	fmt.Printf("%s└%s%s\n", Dim, strings.Repeat("─", maxLen+2), "┘"+Reset)
}

// PrintBox 打印盒子
func PrintBox(content string, title string) {
	lines := strings.Split(content, "\n")
	maxLen := len(title) + 4
	for _, line := range lines {
		// 去除 ANSI 颜色代码计算实际长度
		plainLine := stripAnsi(line)
		if len(plainLine) > maxLen {
			maxLen = len(plainLine)
		}
	}
	maxLen += 2

	// 顶部
	if title != "" {
		titlePart := "─ " + title + " "
		fmt.Println(Dim + "╭" + titlePart + strings.Repeat("─", maxLen-len(title)-3) + "╮" + Reset)
	} else {
		fmt.Println(Dim + "╭" + strings.Repeat("─", maxLen) + "╮" + Reset)
	}

	// 内容
	for _, line := range lines {
		plainLine := stripAnsi(line)
		padding := maxLen - len(plainLine) - 2
		if padding < 0 {
			padding = 0
		}
		fmt.Printf("%s│%s %s%s %s│%s\n", Dim, Reset, line, strings.Repeat(" ", padding), Dim, Reset)
	}

	// 底部
	fmt.Println(Dim + "╰" + strings.Repeat("─", maxLen) + "╯" + Reset)
}

// stripAnsi 去除 ANSI 转义码
func stripAnsi(str string) string {
	// 简单实现，移除所有 \033[...m 格式的转义码
	result := str
	for {
		start := strings.Index(result, "\033[")
		if start == -1 {
			break
		}
		end := strings.Index(result[start:], "m")
		if end == -1 {
			break
		}
		result = result[:start] + result[start+end+1:]
	}
	return result
}

// TaskProgress 任务进度追踪器
type TaskProgress struct {
	Tasks       []string
	Current     int
	StartTime   time.Time
	ShowSpinner bool
	spinnerIdx  int
	spinnerChars []string
}

// NewTaskProgress 创建任务进度追踪器
func NewTaskProgress(tasks []string) *TaskProgress {
	return &TaskProgress{
		Tasks:        tasks,
		Current:      0,
		StartTime:    time.Now(),
		ShowSpinner:  true,
		spinnerIdx:   0,
		spinnerChars: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
	}
}

// Start 开始显示进度
func (t *TaskProgress) Start() {
	t.StartTime = time.Now()
	t.Current = 0
	fmt.Print("\033[?25l") // 隐藏光标
}

// NextTask 进入下一个任务
func (t *TaskProgress) NextTask() {
	t.Current++
	t.spinnerIdx = 0
}

// Complete 完成所有任务
func (t *TaskProgress) Complete() {
	fmt.Print("\033[?25h") // 显示光标
	fmt.Println()
}

// Update 更新进度显示
func (t *TaskProgress) Update() {
	if t.Current >= len(t.Tasks) {
		return
	}

	// 清除当前行
	fmt.Print("\r\033[K")

	// 计算进度
	percent := float64(t.Current) / float64(len(t.Tasks)) * 100
	elapsed := time.Since(t.StartTime)

	// 进度条
	bar := NewProgressBar(len(t.Tasks))
	bar.Current = t.Current
	bar.Width = 20
	bar.ShowCount = false
	bar.ShowPercent = false

	// Spinner
	spinner := t.spinnerChars[t.spinnerIdx%len(t.spinnerChars)]
	t.spinnerIdx++

	// 当前任务
	currentTask := t.Tasks[t.Current]

	// 渲染输出
	fmt.Printf("%s %s %s%3.0f%%%s %s%s%s [%s]",
		BrightCyan+spinner+Reset,
		bar.Render(),
		BrightGreen, percent, Reset,
		Dim, currentTask, Reset,
		formatDuration(elapsed))
}

// UpdateWithMessage 带消息更新
func (t *TaskProgress) UpdateWithMessage(msg string) {
	fmt.Print("\r\033[K")

	percent := float64(t.Current) / float64(len(t.Tasks)) * 100
	elapsed := time.Since(t.StartTime)

	bar := NewProgressBar(len(t.Tasks))
	bar.Current = t.Current
	bar.Width = 20
	bar.ShowCount = false
	bar.ShowPercent = false

	spinner := t.spinnerChars[t.spinnerIdx%len(t.spinnerChars)]
	t.spinnerIdx++

	fmt.Printf("%s %s %s%3.0f%%%s %s%s%s [%s]",
		BrightCyan+spinner+Reset,
		bar.Render(),
		BrightGreen, percent, Reset,
		Dim, msg, Reset,
		formatDuration(elapsed))
}

// Done 标记当前任务完成
func (t *TaskProgress) Done(msg string) {
	fmt.Print("\r\033[K")

	percent := float64(t.Current+1) / float64(len(t.Tasks)) * 100

	bar := NewProgressBar(len(t.Tasks))
	bar.Current = t.Current + 1
	bar.Width = 20
	bar.ShowCount = false
	bar.ShowPercent = false

	fmt.Printf("%s %s %s%3.0f%%%s %s\n",
		BrightGreen+"✓"+Reset,
		bar.Render(),
		BrightGreen, percent, Reset,
		msg)

	t.NextTask()
}

// Error 显示错误
func (t *TaskProgress) Error(msg string) {
	fmt.Print("\r\033[K")
	fmt.Printf("%s %s\n", BrightRed+"✗"+Reset, msg)
}

// formatDuration 格式化时间
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%.1fm", d.Minutes())
}

// AnalysisProgress 分析进度（用于项目分析）
type AnalysisProgress struct {
	*TaskProgress
	ProjectName string
}

// NewAnalysisProgress 创建分析进度
func NewAnalysisProgress(projectName string) *AnalysisProgress {
	tasks := []string{
		"检测项目语言",
		"检测项目类型",
		"分析依赖关系",
		"分析项目结构",
		"识别设计模式",
		"识别核心模块",
		"提取技术点",
		"计算复杂度",
		"生成学习建议",
	}

	return &AnalysisProgress{
		TaskProgress: NewTaskProgress(tasks),
		ProjectName:  projectName,
	}
}

// RenderHeader 渲染标题
func (a *AnalysisProgress) RenderHeader() {
	fmt.Printf("\n%s%s 分析项目: %s%s\n\n",
		Bold, BrightCyan, a.ProjectName, Reset)
}

// RenderSummary 渲染完成摘要
func (a *AnalysisProgress) RenderSummary() {
	elapsed := time.Since(a.StartTime)
	fmt.Printf("\n%s✓ 分析完成%s (耗时: %s)\n\n",
		BrightGreen, Reset, formatDuration(elapsed))
}
