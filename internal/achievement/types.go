package achievement

import "time"

// Category 成就类别
type Category string

const (
	CategoryLearning  Category = "learning"  // 学习相关
	CategoryExplorer  Category = "explorer"  // 探索相关
	CategoryMaster    Category = "master"    // 精通相关
	CategoryStreak    Category = "streak"    // 连续相关
	CategorySpecial   Category = "special"   // 特殊成就
)

// Rarity 稀有度
type Rarity string

const (
	RarityCommon    Rarity = "common"    // 普通 - 白色
	RarityUncommon  Rarity = "uncommon"  // 稀有 - 绿色
	RarityRare      Rarity = "rare"      // 精良 - 蓝色
	RarityEpic      Rarity = "epic"      // 史诗 - 紫色
	RarityLegendary Rarity = "legendary" // 传说 - 橙色
)

// Achievement 成就定义
type Achievement struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Category    Category `json:"category"`
	Rarity      Rarity   `json:"rarity"`
	Points      int      `json:"points"`
	Hidden      bool     `json:"hidden"` // 是否隐藏成就
	Condition   Condition `json:"-"`     // 解锁条件
}

// Condition 解锁条件
type Condition struct {
	Type      string      `json:"type"`
	Target    int         `json:"target"`
	Parameter interface{} `json:"parameter,omitempty"`
}

// UnlockedAchievement 已解锁的成就
type UnlockedAchievement struct {
	AchievementID string    `json:"achievement_id"`
	UnlockedAt    time.Time `json:"unlocked_at"`
	Progress      int       `json:"progress,omitempty"` // 进度型成就的当前进度
}

// UserAchievements 用户成就数据
type UserAchievements struct {
	Unlocked     []UnlockedAchievement `json:"unlocked"`
	TotalPoints  int                   `json:"total_points"`
	CurrentStreak int                  `json:"current_streak"` // 连续学习天数
	LastActive   time.Time             `json:"last_active"`
	Stats        UserStats             `json:"stats"`
}

// UserStats 用户统计
type UserStats struct {
	TotalDemosCompleted   int            `json:"total_demos_completed"`
	TotalTimeSpent        int            `json:"total_time_spent"` // 分钟
	TechsUnlocked         int            `json:"techs_unlocked"`
	DemosByCategory       map[string]int `json:"demos_by_category"`
	LongestStreak         int            `json:"longest_streak"`
	FirstDemoDate         time.Time      `json:"first_demo_date"`
	AnalysisCount         int            `json:"analysis_count"`
	ProjectsGenerated     int            `json:"projects_generated"`
}

// NewUserAchievements 创建用户成就数据
func NewUserAchievements() *UserAchievements {
	return &UserAchievements{
		Unlocked:    make([]UnlockedAchievement, 0),
		TotalPoints: 0,
		Stats: UserStats{
			DemosByCategory: make(map[string]int),
		},
	}
}

// IsUnlocked 检查成就是否已解锁
func (ua *UserAchievements) IsUnlocked(achievementID string) bool {
	for _, u := range ua.Unlocked {
		if u.AchievementID == achievementID {
			return true
		}
	}
	return false
}

// Unlock 解锁成就
func (ua *UserAchievements) Unlock(achievement *Achievement) bool {
	if ua.IsUnlocked(achievement.ID) {
		return false
	}

	ua.Unlocked = append(ua.Unlocked, UnlockedAchievement{
		AchievementID: achievement.ID,
		UnlockedAt:    time.Now(),
	})
	ua.TotalPoints += achievement.Points

	return true
}

// GetUnlockedCount 获取已解锁数量
func (ua *UserAchievements) GetUnlockedCount() int {
	return len(ua.Unlocked)
}
