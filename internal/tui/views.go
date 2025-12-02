package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderMainMenu 渲染主菜单
func (m Model) renderMainMenu() string {
	var b strings.Builder

	// 标题
	title := TitleStyle.Render("🔨 Rebuild - 从零学习开源项目")
	b.WriteString(title)
	b.WriteString("\n\n")

	// 菜单选项
	menu := []struct {
		key  string
		name string
		desc string
	}{
		{"1", "Demo 学习", "通过独立 Demo 学习核心技术"},
		{"2", "技术选择", "选择已掌握的技术点"},
		{"3", "学习进度", "查看当前学习进度"},
	}

	for _, item := range menu {
		key := SelectedStyle.Render(fmt.Sprintf(" %s ", item.key))
		name := SubtitleStyle.Render(item.name)
		desc := DimStyle.Render(item.desc)
		b.WriteString(fmt.Sprintf("  %s %s\n", key, name))
		b.WriteString(fmt.Sprintf("       %s\n\n", desc))
	}

	// 帮助信息
	help := HelpStyle.Render("按数字键选择 • q 退出")
	b.WriteString("\n" + help)

	return BoxStyle.Render(b.String())
}

// renderDemoList 渲染 Demo 列表
func (m Model) renderDemoList() string {
	return m.demoList.View()
}

// renderDemoDetail 渲染 Demo 详情
func (m Model) renderDemoDetail() string {
	if m.currentDemo == nil {
		return "No demo selected"
	}

	var b strings.Builder

	// 标题
	title := TitleStyle.Render(fmt.Sprintf("🎯 %s", m.currentDemo.Title))
	b.WriteString(title)
	b.WriteString("\n\n")

	// 目标
	b.WriteString(SubtitleStyle.Render("目标: "))
	b.WriteString(m.currentDemo.Goal)
	b.WriteString("\n\n")

	// 元信息
	meta := fmt.Sprintf("预计时间: %d 分钟 | 步骤: %d",
		m.currentDemo.EstimatedMin,
		len(m.currentDemo.Steps))
	b.WriteString(DimStyle.Render(meta))
	b.WriteString("\n\n")

	// 先修技术
	if len(m.currentDemo.Prerequisites) > 0 {
		b.WriteString(SubtitleStyle.Render("先修技术: "))
		b.WriteString(strings.Join(m.currentDemo.Prerequisites, ", "))
		b.WriteString("\n\n")
	}

	// 关联技术
	if m.currentDemo.TechID != "" {
		b.WriteString(SubtitleStyle.Render("关联技术: "))
		b.WriteString(m.currentDemo.TechID)
		b.WriteString("\n\n")
	}

	// 步骤预览
	b.WriteString(SubtitleStyle.Render("步骤概览:"))
	b.WriteString("\n")
	for i, step := range m.currentDemo.Steps {
		b.WriteString(fmt.Sprintf("  %d. %s\n", i+1, step.Title))
	}

	// 消息
	if m.message != "" {
		b.WriteString("\n")
		b.WriteString(SuccessStyle.Render(m.message))
	}

	// 帮助
	help := HelpStyle.Render("Enter 开始学习 • Esc 返回")
	b.WriteString("\n\n" + help)

	return BoxStyle.Render(b.String())
}

// renderDemoStep 渲染 Demo 步骤
func (m Model) renderDemoStep() string {
	if m.currentDemo == nil || m.currentStep == nil {
		return "No step selected"
	}

	var b strings.Builder

	// 标题栏
	stepTitle := fmt.Sprintf("📝 Step %d/%d: %s",
		m.stepIndex+1,
		len(m.currentDemo.Steps),
		m.currentStep.Title)
	b.WriteString(TitleStyle.Render(stepTitle))
	b.WriteString("\n\n")

	// 内容视口
	b.WriteString(m.viewport.View())
	b.WriteString("\n")

	// 进度条
	progress := float64(m.stepIndex+1) / float64(len(m.currentDemo.Steps))
	progressBar := renderProgressBar(progress, 30)
	b.WriteString(progressBar)
	b.WriteString("\n")

	// 帮助
	help := HelpStyle.Render("n 下一步 • p 上一步 • Esc 返回详情")
	b.WriteString(help)

	return b.String()
}

// renderStepContent 渲染步骤内容
func (m Model) renderStepContent() string {
	if m.currentStep == nil {
		return ""
	}

	var b strings.Builder

	// 解释
	b.WriteString(m.currentStep.Explanation)
	b.WriteString("\n\n")

	// 代码
	if m.currentStep.Code != "" {
		b.WriteString(SubtitleStyle.Render("代码:"))
		b.WriteString("\n")
		b.WriteString(CodeStyle.Render(m.currentStep.Code))
		b.WriteString("\n")
	}

	// 运行命令
	if m.currentStep.RunCommand != "" {
		b.WriteString(SubtitleStyle.Render("运行命令: "))
		b.WriteString(WarningStyle.Render(m.currentStep.RunCommand))
		b.WriteString("\n\n")
	}

	// 预期结果
	if m.currentStep.Expected != "" {
		b.WriteString(SubtitleStyle.Render("预期结果: "))
		b.WriteString(m.currentStep.Expected)
		b.WriteString("\n\n")
	}

	// 提示
	if len(m.currentStep.Tips) > 0 {
		b.WriteString(SubtitleStyle.Render("提示:"))
		b.WriteString("\n")
		for _, tip := range m.currentStep.Tips {
			b.WriteString(fmt.Sprintf("  %s %s\n", IconBullet, tip))
		}
	}

	return b.String()
}

// renderTechSelector 渲染技术选择器
func (m Model) renderTechSelector() string {
	var b strings.Builder

	b.WriteString(m.techList.View())
	b.WriteString("\n")

	// 已选择数量
	selected := 0
	for _, v := range m.selectedTech {
		if v {
			selected++
		}
	}

	info := fmt.Sprintf("已选择 %d 项技术", selected)
	b.WriteString(DimStyle.Render(info))
	b.WriteString("\n")

	help := HelpStyle.Render("Space 选择/取消 • Enter 确认 • Esc 返回")
	b.WriteString(help)

	return b.String()
}

// renderProgress 渲染学习进度
func (m Model) renderProgress() string {
	progress := m.runner.GetProgress()

	var b strings.Builder

	// 标题
	b.WriteString(TitleStyle.Render("📊 学习进度"))
	b.WriteString("\n\n")

	// 统计
	stats := []struct {
		label string
		value string
	}{
		{"已完成 Demo", fmt.Sprintf("%d 个", len(progress.CompletedDemos))},
		{"已解锁技术", fmt.Sprintf("%d 个", len(progress.UnlockedTechs))},
		{"总学习时间", fmt.Sprintf("%d 分钟", progress.TotalTime)},
	}

	for _, stat := range stats {
		b.WriteString(fmt.Sprintf("  %s: %s\n",
			SubtitleStyle.Render(stat.label),
			stat.value))
	}

	// 当前进行中
	if progress.CurrentDemo != "" {
		b.WriteString("\n")
		b.WriteString(WarningStyle.Render(fmt.Sprintf("🔄 进行中: %s (步骤 %d)",
			progress.CurrentDemo, progress.CurrentStep+1)))
		b.WriteString("\n")
	}

	// 已完成列表
	if len(progress.CompletedDemos) > 0 {
		b.WriteString("\n")
		b.WriteString(SubtitleStyle.Render("已完成:"))
		b.WriteString("\n")
		for _, id := range progress.CompletedDemos {
			b.WriteString(fmt.Sprintf("  %s %s\n", SuccessStyle.Render(IconCheck), id))
		}
	}

	// 已解锁技术
	if len(progress.UnlockedTechs) > 0 {
		b.WriteString("\n")
		b.WriteString(SubtitleStyle.Render("已解锁技术:"))
		b.WriteString("\n")
		for _, tech := range progress.UnlockedTechs {
			b.WriteString(fmt.Sprintf("  %s %s\n", SuccessStyle.Render("🔓"), tech))
		}
	}

	// 帮助
	help := HelpStyle.Render("Esc 返回")
	b.WriteString("\n" + help)

	return BoxStyle.Render(b.String())
}

// renderProgressBar 渲染进度条
func renderProgressBar(progress float64, width int) string {
	filled := int(progress * float64(width))
	empty := width - filled

	bar := ProgressStyle.Render(strings.Repeat("█", filled)) +
		DimStyle.Render(strings.Repeat("░", empty))

	percent := fmt.Sprintf(" %.0f%%", progress*100)

	return lipgloss.JoinHorizontal(lipgloss.Left, bar, percent)
}
