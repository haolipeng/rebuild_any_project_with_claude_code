package achievement

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/rebuild-any-project/rebuild/internal/output"
)

// Manager 成就管理器
type Manager struct {
	dataDir      string
	achievements *UserAchievements
}

// NewManager 创建管理器
func NewManager(dataDir string) *Manager {
	m := &Manager{
		dataDir: dataDir,
	}
	m.load()
	return m
}

// load 加载成就数据
func (m *Manager) load() {
	achievementFile := filepath.Join(m.dataDir, "achievements.json")
	data, err := os.ReadFile(achievementFile)
	if err != nil {
		m.achievements = NewUserAchievements()
		return
	}

	var achievements UserAchievements
	if err := json.Unmarshal(data, &achievements); err != nil {
		m.achievements = NewUserAchievements()
		return
	}

	m.achievements = &achievements
}

// save 保存成就数据
func (m *Manager) save() error {
	if err := os.MkdirAll(m.dataDir, 0755); err != nil {
		return err
	}

	achievementFile := filepath.Join(m.dataDir, "achievements.json")
	data, err := json.MarshalIndent(m.achievements, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(achievementFile, data, 0644)
}

// GetUserAchievements 获取用户成就
func (m *Manager) GetUserAchievements() *UserAchievements {
	return m.achievements
}

// CheckAndUnlock 检查并解锁成就
func (m *Manager) CheckAndUnlock(event string, data interface{}) []*Achievement {
	var unlocked []*Achievement

	// 更新最后活跃时间
	m.updateStreak()

	switch event {
	case "demo_completed":
		unlocked = m.checkDemoAchievements(data)
	case "analysis_completed":
		unlocked = m.checkAnalysisAchievements()
	case "project_generated":
		unlocked = m.checkGenerateAchievements()
	case "crosslang_used":
		unlocked = m.checkCrosslangAchievements()
	}

	// 检查通用成就
	unlocked = append(unlocked, m.checkGeneralAchievements()...)

	if len(unlocked) > 0 {
		m.save()
	}

	return unlocked
}

// updateStreak 更新连续天数
func (m *Manager) updateStreak() {
	now := time.Now()
	lastActive := m.achievements.LastActive

	if lastActive.IsZero() {
		m.achievements.CurrentStreak = 1
	} else {
		// 检查是否是连续的天
		lastDay := lastActive.Truncate(24 * time.Hour)
		today := now.Truncate(24 * time.Hour)
		diff := today.Sub(lastDay).Hours() / 24

		if diff == 1 {
			// 连续天
			m.achievements.CurrentStreak++
			if m.achievements.CurrentStreak > m.achievements.Stats.LongestStreak {
				m.achievements.Stats.LongestStreak = m.achievements.CurrentStreak
			}
		} else if diff > 1 {
			// 断了
			m.achievements.CurrentStreak = 1
		}
		// diff == 0 表示同一天，不做处理
	}

	m.achievements.LastActive = now
}

// checkDemoAchievements 检查 Demo 相关成就
func (m *Manager) checkDemoAchievements(data interface{}) []*Achievement {
	var unlocked []*Achievement

	// 更新统计
	m.achievements.Stats.TotalDemosCompleted++

	// 检查时间相关成就
	hour := time.Now().Hour()
	if hour >= 2 && hour < 5 {
		if a := m.tryUnlock("night-owl"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if hour >= 5 && hour < 7 {
		if a := m.tryUnlock("early-bird"); a != nil {
			unlocked = append(unlocked, a)
		}
	}

	// 首次完成
	if m.achievements.Stats.TotalDemosCompleted == 1 {
		if a := m.tryUnlock("first-demo"); a != nil {
			unlocked = append(unlocked, a)
		}
		m.achievements.Stats.FirstDemoDate = time.Now()
	}

	// 数量成就
	count := m.achievements.Stats.TotalDemosCompleted
	if count >= 3 {
		if a := m.tryUnlock("demo-3"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if count >= 5 {
		if a := m.tryUnlock("demo-5"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if count >= 10 {
		if a := m.tryUnlock("demo-10"); a != nil {
			unlocked = append(unlocked, a)
		}
	}

	// 检查时间
	if timeSpent, ok := data.(int); ok {
		m.achievements.Stats.TotalTimeSpent += timeSpent
		if timeSpent <= 10 {
			if a := m.tryUnlock("speedrunner"); a != nil {
				unlocked = append(unlocked, a)
			}
		}
		if timeSpent >= 120 {
			if a := m.tryUnlock("marathon"); a != nil {
				unlocked = append(unlocked, a)
			}
		}
	}

	return unlocked
}

// checkAnalysisAchievements 检查分析相关成就
func (m *Manager) checkAnalysisAchievements() []*Achievement {
	var unlocked []*Achievement

	m.achievements.Stats.AnalysisCount++

	if m.achievements.Stats.AnalysisCount == 1 {
		if a := m.tryUnlock("first-analysis"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if m.achievements.Stats.AnalysisCount >= 5 {
		if a := m.tryUnlock("analysis-5"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if m.achievements.Stats.AnalysisCount >= 10 {
		if a := m.tryUnlock("analysis-10"); a != nil {
			unlocked = append(unlocked, a)
		}
	}

	return unlocked
}

// checkGenerateAchievements 检查生成相关成就
func (m *Manager) checkGenerateAchievements() []*Achievement {
	var unlocked []*Achievement

	m.achievements.Stats.ProjectsGenerated++

	if m.achievements.Stats.ProjectsGenerated == 1 {
		if a := m.tryUnlock("first-generate"); a != nil {
			unlocked = append(unlocked, a)
		}
	}

	return unlocked
}

// checkCrosslangAchievements 检查跨语言相关成就
func (m *Manager) checkCrosslangAchievements() []*Achievement {
	var unlocked []*Achievement

	if a := m.tryUnlock("crosslang"); a != nil {
		unlocked = append(unlocked, a)
	}

	return unlocked
}

// checkGeneralAchievements 检查通用成就
func (m *Manager) checkGeneralAchievements() []*Achievement {
	var unlocked []*Achievement

	// 连续天数成就
	streak := m.achievements.CurrentStreak
	if streak >= 3 {
		if a := m.tryUnlock("streak-3"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if streak >= 7 {
		if a := m.tryUnlock("streak-7"); a != nil {
			unlocked = append(unlocked, a)
		}
	}
	if streak >= 30 {
		if a := m.tryUnlock("streak-30"); a != nil {
			unlocked = append(unlocked, a)
		}
	}

	// 点数成就
	if m.achievements.TotalPoints >= 500 {
		if a := m.tryUnlock("perfectionist"); a != nil {
			unlocked = append(unlocked, a)
		}
	}

	return unlocked
}

// tryUnlock 尝试解锁成就
func (m *Manager) tryUnlock(achievementID string) *Achievement {
	achievement := GetAchievement(achievementID)
	if achievement == nil {
		return nil
	}

	if m.achievements.Unlock(achievement) {
		return achievement
	}

	return nil
}

// UpdateTechCount 更新技术计数
func (m *Manager) UpdateTechCount(count int) []*Achievement {
	var unlocked []*Achievement

	m.achievements.Stats.TechsUnlocked = count

	if count >= 10 {
		if a := m.tryUnlock("tech-10"); a != nil {
			unlocked = append(unlocked, a)
			m.save()
		}
	}

	return unlocked
}

// PrintUnlocked 打印解锁的成就
func (m *Manager) PrintUnlocked(achievements []*Achievement) {
	if len(achievements) == 0 {
		return
	}

	fmt.Println()
	fmt.Printf("  %s%s🏆 成就解锁！%s\n", output.Bold, output.BrightYellow, output.Reset)
	fmt.Println()

	for _, a := range achievements {
		color := getRarityColor(a.Rarity)
		rarityName := getRarityName(a.Rarity)

		fmt.Printf("  %s┌─────────────────────────────────────┐%s\n", output.Dim, output.Reset)
		fmt.Printf("  %s│%s  %s %s%s%s%s\n",
			output.Dim, output.Reset,
			a.Icon,
			color, output.Bold, a.Name, output.Reset)
		fmt.Printf("  %s│%s  %s%s%s\n",
			output.Dim, output.Reset,
			output.Dim, a.Description, output.Reset)
		fmt.Printf("  %s│%s  %s%s%s  +%d 点数\n",
			output.Dim, output.Reset,
			color, rarityName, output.Reset, a.Points)
		fmt.Printf("  %s└─────────────────────────────────────┘%s\n", output.Dim, output.Reset)
		fmt.Println()
	}
}

// PrintSummary 打印成就摘要
func (m *Manager) PrintSummary() {
	total := len(AllAchievements)
	unlocked := m.achievements.GetUnlockedCount()
	totalPoints := GetTotalPoints()
	userPoints := m.achievements.TotalPoints

	// 进度条
	progress := float64(unlocked) / float64(total)
	barWidth := 20
	filled := int(progress * float64(barWidth))
	empty := barWidth - filled

	fmt.Println()
	output.PrintHeader("成就总览")

	// 统计信息
	kvTable := output.NewKeyValueTable()
	kvTable.Add("已解锁", fmt.Sprintf("%s%d/%d%s", output.BrightGreen, unlocked, total, output.Reset))
	kvTable.Add("成就点数", fmt.Sprintf("%s%d/%d%s", output.BrightYellow, userPoints, totalPoints, output.Reset))
	kvTable.Add("连续天数", fmt.Sprintf("%s%d 天%s", output.BrightCyan, m.achievements.CurrentStreak, output.Reset))
	kvTable.Add("最长连续", fmt.Sprintf("%s%d 天%s", output.BrightMagenta, m.achievements.Stats.LongestStreak, output.Reset))
	kvTable.Print()

	// 进度条
	fmt.Println()
	fmt.Printf("  完成度: %s%s%s%s %.0f%%\n",
		output.BrightGreen,
		repeatString("█", filled),
		output.Dim,
		repeatString("░", empty),
		progress*100)
}

// PrintAllAchievements 打印所有成就
func (m *Manager) PrintAllAchievements() {
	m.PrintSummary()

	// 按类别分组显示
	categories := []Category{
		CategoryLearning,
		CategoryExplorer,
		CategoryMaster,
		CategoryStreak,
		CategorySpecial,
	}

	categoryNames := map[Category]string{
		CategoryLearning: "📚 学习成就",
		CategoryExplorer: "🔍 探索成就",
		CategoryMaster:   "⭐ 精通成就",
		CategoryStreak:   "🔥 坚持成就",
		CategorySpecial:  "💎 特殊成就",
	}

	for _, category := range categories {
		achievements := GetByCategory(category)
		if len(achievements) == 0 {
			continue
		}

		fmt.Println()
		output.PrintSubHeader(categoryNames[category])

		for _, a := range achievements {
			if a.Hidden && !m.achievements.IsUnlocked(a.ID) {
				// 隐藏未解锁的成就
				fmt.Printf("  %s???%s %s??? %s\n",
					output.Dim, output.Reset,
					output.Dim, output.Reset)
				continue
			}

			isUnlocked := m.achievements.IsUnlocked(a.ID)
			color := getRarityColor(a.Rarity)

			var status string
			if isUnlocked {
				status = output.BrightGreen + "✓" + output.Reset
			} else {
				status = output.Dim + "○" + output.Reset
			}

			name := a.Name
			if !isUnlocked {
				name = output.Dim + name + output.Reset
			} else {
				name = color + name + output.Reset
			}

			fmt.Printf("  %s %s %s  %s+%d%s\n",
				status, a.Icon, name, output.Dim, a.Points, output.Reset)
		}
	}
}

// PrintStats 打印统计信息
func (m *Manager) PrintStats() {
	stats := m.achievements.Stats

	fmt.Println()
	output.PrintHeader("学习统计")

	kvTable := output.NewKeyValueTable()
	kvTable.Add("完成 Demo", fmt.Sprintf("%d 个", stats.TotalDemosCompleted))
	kvTable.Add("学习时间", fmt.Sprintf("%d 分钟", stats.TotalTimeSpent))
	kvTable.Add("解锁技术", fmt.Sprintf("%d 项", stats.TechsUnlocked))
	kvTable.Add("分析项目", fmt.Sprintf("%d 个", stats.AnalysisCount))
	kvTable.Add("生成项目", fmt.Sprintf("%d 个", stats.ProjectsGenerated))
	kvTable.Print()
}

// getRarityColor 获取稀有度颜色
func getRarityColor(rarity Rarity) string {
	switch rarity {
	case RarityCommon:
		return output.White
	case RarityUncommon:
		return output.BrightGreen
	case RarityRare:
		return output.BrightBlue
	case RarityEpic:
		return output.BrightMagenta
	case RarityLegendary:
		return output.BrightYellow
	default:
		return output.Reset
	}
}

// getRarityName 获取稀有度名称
func getRarityName(rarity Rarity) string {
	switch rarity {
	case RarityCommon:
		return "普通"
	case RarityUncommon:
		return "稀有"
	case RarityRare:
		return "精良"
	case RarityEpic:
		return "史诗"
	case RarityLegendary:
		return "传说"
	default:
		return ""
	}
}

func repeatString(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}
