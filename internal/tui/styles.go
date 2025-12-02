package tui

import "github.com/charmbracelet/lipgloss"

// 颜色定义
var (
	primaryColor   = lipgloss.Color("#7C3AED") // 紫色
	secondaryColor = lipgloss.Color("#10B981") // 绿色
	accentColor    = lipgloss.Color("#F59E0B") // 橙色
	errorColor     = lipgloss.Color("#EF4444") // 红色
	mutedColor     = lipgloss.Color("#6B7280") // 灰色
	bgColor        = lipgloss.Color("#1F2937") // 深灰背景
)

// 基础样式
var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginBottom(1)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(secondaryColor)

	SelectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(primaryColor).
			Padding(0, 1)

	NormalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D1D5DB")).
			Padding(0, 1)

	DimStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true)

	WarningStyle = lipgloss.NewStyle().
			Foreground(accentColor)

	CodeStyle = lipgloss.NewStyle().
			Background(bgColor).
			Foreground(lipgloss.Color("#E5E7EB")).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2)

	HelpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)

	ProgressStyle = lipgloss.NewStyle().
			Foreground(secondaryColor)

	StepNumberStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	CheckedStyle = lipgloss.NewStyle().
			Foreground(secondaryColor)

	UncheckedStyle = lipgloss.NewStyle().
			Foreground(mutedColor)
)

// 图标
const (
	IconCheck    = "✓"
	IconCross    = "✗"
	IconArrow    = "→"
	IconBullet   = "•"
	IconStar     = "★"
	IconStarHalf = "☆"
	IconBox      = "□"
	IconBoxCheck = "☑"
	IconPlay     = "▶"
	IconPause    = "⏸"
	IconInfo     = "ℹ"
	IconWarning  = "⚠"
)
