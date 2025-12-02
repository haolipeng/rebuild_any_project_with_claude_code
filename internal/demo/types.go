package demo

// Demo 定义
type Demo struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Goal          string     `json:"goal"`
	EstimatedMin  int        `json:"estimated_min"`
	Prerequisites []string   `json:"prerequisites"`
	Steps         []DemoStep `json:"steps"`
	FinalCode     string     `json:"final_code"`
	Exercises     []Exercise `json:"exercises"`
	TechID        string     `json:"tech_id"` // 关联的技术点
}

// DemoStep Demo 步骤
type DemoStep struct {
	Order       int      `json:"order"`
	Title       string   `json:"title"`
	Explanation string   `json:"explanation"`
	Code        string   `json:"code"`
	CodeDiff    string   `json:"code_diff"`
	RunCommand  string   `json:"run_command"`
	Expected    string   `json:"expected"`
	Tips        []string `json:"tips"`
}

// Exercise 练习题
type Exercise struct {
	Question string   `json:"question"`
	Hints    []string `json:"hints"`
	Answer   string   `json:"answer"`
}

// UserProgress 用户学习进度
type UserProgress struct {
	CompletedDemos []string          `json:"completed_demos"`
	CurrentDemo    string            `json:"current_demo"`
	CurrentStep    int               `json:"current_step"`
	UnlockedTechs  []string          `json:"unlocked_techs"`
	TotalTime      int               `json:"total_time"` // 分钟
	StepProgress   map[string]int    `json:"step_progress"` // demo_id -> last_completed_step
}

// NewUserProgress 创建新的用户进度
func NewUserProgress() *UserProgress {
	return &UserProgress{
		CompletedDemos: []string{},
		UnlockedTechs:  []string{},
		StepProgress:   make(map[string]int),
	}
}

// IsCompleted 检查 Demo 是否完成
func (p *UserProgress) IsCompleted(demoID string) bool {
	for _, id := range p.CompletedDemos {
		if id == demoID {
			return true
		}
	}
	return false
}

// CompleteDemo 标记 Demo 完成
func (p *UserProgress) CompleteDemo(demoID string, techID string, timeSpent int) {
	if !p.IsCompleted(demoID) {
		p.CompletedDemos = append(p.CompletedDemos, demoID)
	}

	// 解锁技术点
	unlocked := false
	for _, id := range p.UnlockedTechs {
		if id == techID {
			unlocked = true
			break
		}
	}
	if !unlocked {
		p.UnlockedTechs = append(p.UnlockedTechs, techID)
	}

	p.TotalTime += timeSpent
}

// GetStepProgress 获取 Demo 的步骤进度
func (p *UserProgress) GetStepProgress(demoID string) int {
	if step, ok := p.StepProgress[demoID]; ok {
		return step
	}
	return 0
}

// SetStepProgress 设置 Demo 的步骤进度
func (p *UserProgress) SetStepProgress(demoID string, step int) {
	p.StepProgress[demoID] = step
}
