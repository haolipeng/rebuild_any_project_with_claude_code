package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rebuild-any-project/rebuild/internal/demo"
)

// Screen 当前屏幕类型
type Screen int

const (
	ScreenMain Screen = iota
	ScreenDemoList
	ScreenDemoDetail
	ScreenDemoStep
	ScreenTechSelector
	ScreenProgress
)

// Model TUI 主模型
type Model struct {
	screen       Screen
	width        int
	height       int
	runner       *demo.Runner
	demoList     list.Model
	techList     list.Model
	viewport     viewport.Model
	currentDemo  *demo.Demo
	currentStep  *demo.DemoStep
	stepIndex    int
	selectedTech map[string]bool
	message      string
	err          error
}

// DemoItem 用于 list 的 Demo 项
type DemoItem struct {
	demo   *demo.Demo
	status *demo.DemoStatus
}

func (i DemoItem) Title() string {
	var marker string
	if i.status.Completed {
		marker = SuccessStyle.Render(IconCheck)
	} else if i.status.Progress > 0 {
		marker = WarningStyle.Render(IconArrow)
	} else {
		marker = DimStyle.Render(IconBox)
	}
	return marker + " " + i.demo.Title
}

func (i DemoItem) Description() string {
	return i.demo.Goal
}

func (i DemoItem) FilterValue() string {
	return i.demo.Title
}

// TechItem 用于 list 的技术项
type TechItem struct {
	ID       string
	Name     string
	Desc     string
	Selected bool
}

func (i TechItem) Title() string {
	var marker string
	if i.Selected {
		marker = CheckedStyle.Render(IconBoxCheck)
	} else {
		marker = UncheckedStyle.Render(IconBox)
	}
	return marker + " " + i.Name
}

func (i TechItem) Description() string {
	return i.Desc
}

func (i TechItem) FilterValue() string {
	return i.Name
}

// NewModel 创建新的 TUI 模型
func NewModel(runner *demo.Runner) Model {
	m := Model{
		screen:       ScreenMain,
		runner:       runner,
		selectedTech: make(map[string]bool),
	}

	// 初始化 demo 列表
	demos := runner.ListDemos()
	statuses := runner.GetAllDemoStatus()
	statusMap := make(map[string]*demo.DemoStatus)
	for i := range statuses {
		statusMap[statuses[i].ID] = &statuses[i]
	}

	var items []list.Item
	for _, d := range demos {
		status := statusMap[d.ID]
		if status == nil {
			status = &demo.DemoStatus{ID: d.ID}
		}
		items = append(items, DemoItem{demo: d, status: status})
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = SelectedStyle
	delegate.Styles.NormalTitle = NormalStyle

	m.demoList = list.New(items, delegate, 0, 0)
	m.demoList.Title = "📚 Demo 列表"
	m.demoList.SetShowStatusBar(false)
	m.demoList.SetFilteringEnabled(false)

	return m
}

// Init 初始化
func (m Model) Init() tea.Cmd {
	return nil
}

// Update 处理消息
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.demoList.SetSize(msg.Width-4, msg.Height-8)
		if m.viewport.Width > 0 {
			m.viewport.Width = msg.Width - 4
			m.viewport.Height = msg.Height - 10
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.screen == ScreenMain {
				return m, tea.Quit
			}
			m.screen = ScreenMain
			return m, nil

		case "esc":
			switch m.screen {
			case ScreenDemoStep:
				m.screen = ScreenDemoDetail
			case ScreenDemoDetail:
				m.screen = ScreenDemoList
			case ScreenDemoList, ScreenTechSelector, ScreenProgress:
				m.screen = ScreenMain
			}
			return m, nil

		case "enter":
			return m.handleEnter()

		case "n":
			if m.screen == ScreenDemoStep {
				return m.nextStep()
			}

		case "p":
			if m.screen == ScreenDemoStep {
				return m.prevStep()
			}

		case " ":
			if m.screen == ScreenTechSelector {
				return m.toggleTech()
			}

		case "1":
			m.screen = ScreenDemoList
			return m, nil
		case "2":
			m.screen = ScreenTechSelector
			m.initTechList()
			return m, nil
		case "3":
			m.screen = ScreenProgress
			return m, nil
		}
	}

	// 更新子组件
	var cmd tea.Cmd
	switch m.screen {
	case ScreenDemoList:
		m.demoList, cmd = m.demoList.Update(msg)
	case ScreenTechSelector:
		m.techList, cmd = m.techList.Update(msg)
	case ScreenDemoStep:
		m.viewport, cmd = m.viewport.Update(msg)
	}

	return m, cmd
}

// handleEnter 处理回车键
func (m Model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case ScreenDemoList:
		if item, ok := m.demoList.SelectedItem().(DemoItem); ok {
			m.currentDemo = item.demo
			m.screen = ScreenDemoDetail
		}

	case ScreenDemoDetail:
		if m.currentDemo != nil && len(m.currentDemo.Steps) > 0 {
			m.stepIndex = 0
			m.currentStep = &m.currentDemo.Steps[0]
			m.initViewport()
			m.screen = ScreenDemoStep

			// 更新进度
			m.runner.StartDemo(m.currentDemo.ID)
		}
	}

	return m, nil
}

// nextStep 下一步
func (m Model) nextStep() (tea.Model, tea.Cmd) {
	if m.currentDemo == nil {
		return m, nil
	}

	if m.stepIndex < len(m.currentDemo.Steps)-1 {
		m.stepIndex++
		m.currentStep = &m.currentDemo.Steps[m.stepIndex]
		m.initViewport()
		m.runner.NextStep()
	} else {
		// 完成 Demo
		m.runner.CompleteCurrentDemo(m.currentDemo.EstimatedMin)
		m.message = "🎉 Demo 完成！"
		m.screen = ScreenDemoDetail
	}

	return m, nil
}

// prevStep 上一步
func (m Model) prevStep() (tea.Model, tea.Cmd) {
	if m.currentDemo == nil {
		return m, nil
	}

	if m.stepIndex > 0 {
		m.stepIndex--
		m.currentStep = &m.currentDemo.Steps[m.stepIndex]
		m.initViewport()
		m.runner.PrevStep()
	}

	return m, nil
}

// toggleTech 切换技术选择
func (m Model) toggleTech() (tea.Model, tea.Cmd) {
	if item, ok := m.techList.SelectedItem().(TechItem); ok {
		m.selectedTech[item.ID] = !m.selectedTech[item.ID]
		m.initTechList()
	}
	return m, nil
}

// initViewport 初始化内容视口
func (m *Model) initViewport() {
	m.viewport = viewport.New(m.width-4, m.height-10)
	m.viewport.SetContent(m.renderStepContent())
}

// initTechList 初始化技术列表
func (m *Model) initTechList() {
	progress := m.runner.GetProgress()
	var items []list.Item

	// 从已解锁的技术中获取
	for _, techID := range progress.UnlockedTechs {
		items = append(items, TechItem{
			ID:       techID,
			Name:     techID,
			Desc:     "已通过 Demo 解锁",
			Selected: m.selectedTech[techID],
		})
	}

	// 如果没有解锁的技术，显示提示
	if len(items) == 0 {
		items = append(items, TechItem{
			ID:       "none",
			Name:     "暂无已解锁技术",
			Desc:     "完成 Demo 学习后解锁",
			Selected: false,
		})
	}

	delegate := list.NewDefaultDelegate()
	m.techList = list.New(items, delegate, m.width-4, m.height-8)
	m.techList.Title = "🔧 选择技术点"
	m.techList.SetShowStatusBar(false)
}

// View 渲染视图
func (m Model) View() string {
	switch m.screen {
	case ScreenMain:
		return m.renderMainMenu()
	case ScreenDemoList:
		return m.renderDemoList()
	case ScreenDemoDetail:
		return m.renderDemoDetail()
	case ScreenDemoStep:
		return m.renderDemoStep()
	case ScreenTechSelector:
		return m.renderTechSelector()
	case ScreenProgress:
		return m.renderProgress()
	default:
		return "Unknown screen"
	}
}
