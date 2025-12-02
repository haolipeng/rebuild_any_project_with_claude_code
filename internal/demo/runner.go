package demo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rebuild-any-project/rebuild/internal/achievement"
)

// Runner Demo 运行器
type Runner struct {
	registry           *Registry
	progress           *UserProgress
	dataDir            string
	achievementManager *achievement.Manager
}

// NewRunner 创建运行器
func NewRunner(dataDir string) *Runner {
	r := &Runner{
		registry:           NewRegistry(),
		dataDir:            dataDir,
		achievementManager: achievement.NewManager(dataDir),
	}
	r.loadProgress()
	return r
}

// loadProgress 加载用户进度
func (r *Runner) loadProgress() {
	progressFile := filepath.Join(r.dataDir, "progress.json")
	data, err := os.ReadFile(progressFile)
	if err != nil {
		r.progress = NewUserProgress()
		return
	}

	var progress UserProgress
	if err := json.Unmarshal(data, &progress); err != nil {
		r.progress = NewUserProgress()
		return
	}

	r.progress = &progress
}

// saveProgress 保存用户进度
func (r *Runner) saveProgress() error {
	if err := os.MkdirAll(r.dataDir, 0755); err != nil {
		return err
	}

	progressFile := filepath.Join(r.dataDir, "progress.json")
	data, err := json.MarshalIndent(r.progress, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(progressFile, data, 0644)
}

// GetProgress 获取用户进度
func (r *Runner) GetProgress() *UserProgress {
	return r.progress
}

// ListDemos 列出所有 Demo
func (r *Runner) ListDemos() []*Demo {
	return r.registry.GetAll()
}

// GetDemo 获取 Demo
func (r *Runner) GetDemo(id string) *Demo {
	return r.registry.Get(id)
}

// StartDemo 开始 Demo
func (r *Runner) StartDemo(demoID string) (*Demo, error) {
	demo := r.registry.Get(demoID)
	if demo == nil {
		return nil, fmt.Errorf("demo not found: %s", demoID)
	}

	// 检查前置条件
	for _, prereq := range demo.Prerequisites {
		if !r.progress.IsCompleted(prereq) {
			return nil, fmt.Errorf("prerequisite not completed: %s", prereq)
		}
	}

	r.progress.CurrentDemo = demoID
	r.progress.CurrentStep = r.progress.GetStepProgress(demoID)
	r.saveProgress()

	return demo, nil
}

// GetCurrentStep 获取当前步骤
func (r *Runner) GetCurrentStep() (*DemoStep, error) {
	if r.progress.CurrentDemo == "" {
		return nil, fmt.Errorf("no demo in progress")
	}

	demo := r.registry.Get(r.progress.CurrentDemo)
	if demo == nil {
		return nil, fmt.Errorf("current demo not found")
	}

	if r.progress.CurrentStep >= len(demo.Steps) {
		return nil, fmt.Errorf("all steps completed")
	}

	return &demo.Steps[r.progress.CurrentStep], nil
}

// NextStep 前进到下一步
func (r *Runner) NextStep() (*DemoStep, error) {
	if r.progress.CurrentDemo == "" {
		return nil, fmt.Errorf("no demo in progress")
	}

	demo := r.registry.Get(r.progress.CurrentDemo)
	if demo == nil {
		return nil, fmt.Errorf("current demo not found")
	}

	r.progress.CurrentStep++
	r.progress.SetStepProgress(r.progress.CurrentDemo, r.progress.CurrentStep)

	if r.progress.CurrentStep >= len(demo.Steps) {
		// Demo 完成
		return nil, nil
	}

	r.saveProgress()
	return &demo.Steps[r.progress.CurrentStep], nil
}

// PrevStep 返回上一步
func (r *Runner) PrevStep() (*DemoStep, error) {
	if r.progress.CurrentDemo == "" {
		return nil, fmt.Errorf("no demo in progress")
	}

	if r.progress.CurrentStep <= 0 {
		return nil, fmt.Errorf("already at first step")
	}

	r.progress.CurrentStep--
	r.progress.SetStepProgress(r.progress.CurrentDemo, r.progress.CurrentStep)
	r.saveProgress()

	demo := r.registry.Get(r.progress.CurrentDemo)
	return &demo.Steps[r.progress.CurrentStep], nil
}

// CompleteCurrentDemo 完成当前 Demo
func (r *Runner) CompleteCurrentDemo(timeSpent int) ([]*achievement.Achievement, error) {
	if r.progress.CurrentDemo == "" {
		return nil, fmt.Errorf("no demo in progress")
	}

	demo := r.registry.Get(r.progress.CurrentDemo)
	if demo == nil {
		return nil, fmt.Errorf("current demo not found")
	}

	r.progress.CompleteDemo(r.progress.CurrentDemo, demo.TechID, timeSpent)
	r.progress.CurrentDemo = ""
	r.progress.CurrentStep = 0

	if err := r.saveProgress(); err != nil {
		return nil, err
	}

	// 检查并解锁成就
	unlocked := r.achievementManager.CheckAndUnlock("demo_completed", timeSpent)

	// 更新技术计数成就
	techCount := len(r.progress.UnlockedTechs)
	techUnlocked := r.achievementManager.UpdateTechCount(techCount)
	unlocked = append(unlocked, techUnlocked...)

	return unlocked, nil
}

// GetUnlockedTechnologies 获取已解锁的技术点
func (r *Runner) GetUnlockedTechnologies() []string {
	return r.progress.UnlockedTechs
}

// GetCompletedDemos 获取已完成的 Demo
func (r *Runner) GetCompletedDemos() []string {
	return r.progress.CompletedDemos
}

// GetTotalTime 获取总学习时间
func (r *Runner) GetTotalTime() int {
	return r.progress.TotalTime
}

// ResetProgress 重置进度
func (r *Runner) ResetProgress() error {
	r.progress = NewUserProgress()
	return r.saveProgress()
}

// GetDemoStatus 获取 Demo 状态
type DemoStatus struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	Progress  int    `json:"progress"` // 0-100
	Steps     int    `json:"steps"`
	Current   int    `json:"current"`
}

// GetAllDemoStatus 获取所有 Demo 的状态
func (r *Runner) GetAllDemoStatus() []DemoStatus {
	var statuses []DemoStatus

	for _, demo := range r.registry.GetAll() {
		status := DemoStatus{
			ID:        demo.ID,
			Title:     demo.Title,
			Completed: r.progress.IsCompleted(demo.ID),
			Steps:     len(demo.Steps),
			Current:   r.progress.GetStepProgress(demo.ID),
		}

		if status.Steps > 0 {
			status.Progress = (status.Current * 100) / status.Steps
		}

		statuses = append(statuses, status)
	}

	return statuses
}

// GetAchievementManager 获取成就管理器
func (r *Runner) GetAchievementManager() *achievement.Manager {
	return r.achievementManager
}

// PrintUnlockedAchievements 打印解锁的成就
func (r *Runner) PrintUnlockedAchievements(achievements []*achievement.Achievement) {
	r.achievementManager.PrintUnlocked(achievements)
}
