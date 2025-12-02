package achievement

// 预定义的成就
var AllAchievements = []*Achievement{
	// ===== 学习类成就 =====
	{
		ID:          "first-demo",
		Name:        "初出茅庐",
		Description: "完成第一个 Demo",
		Icon:        "🎯",
		Category:    CategoryLearning,
		Rarity:      RarityCommon,
		Points:      10,
	},
	{
		ID:          "demo-3",
		Name:        "学有所成",
		Description: "完成 3 个 Demo",
		Icon:        "📚",
		Category:    CategoryLearning,
		Rarity:      RarityUncommon,
		Points:      25,
	},
	{
		ID:          "demo-5",
		Name:        "勤学苦练",
		Description: "完成 5 个 Demo",
		Icon:        "🎓",
		Category:    CategoryLearning,
		Rarity:      RarityRare,
		Points:      50,
	},
	{
		ID:          "demo-10",
		Name:        "融会贯通",
		Description: "完成 10 个 Demo",
		Icon:        "🏆",
		Category:    CategoryLearning,
		Rarity:      RarityEpic,
		Points:      100,
	},
	{
		ID:          "demo-all",
		Name:        "学究天人",
		Description: "完成所有 Demo",
		Icon:        "👑",
		Category:    CategoryLearning,
		Rarity:      RarityLegendary,
		Points:      200,
	},

	// ===== 探索类成就 =====
	{
		ID:          "first-analysis",
		Name:        "代码考古学家",
		Description: "第一次分析项目",
		Icon:        "🔍",
		Category:    CategoryExplorer,
		Rarity:      RarityCommon,
		Points:      10,
	},
	{
		ID:          "analysis-5",
		Name:        "项目猎人",
		Description: "分析 5 个项目",
		Icon:        "🎯",
		Category:    CategoryExplorer,
		Rarity:      RarityUncommon,
		Points:      30,
	},
	{
		ID:          "analysis-10",
		Name:        "代码侦探",
		Description: "分析 10 个项目",
		Icon:        "🕵️",
		Category:    CategoryExplorer,
		Rarity:      RarityRare,
		Points:      60,
	},
	{
		ID:          "first-generate",
		Name:        "创造者",
		Description: "第一次生成项目",
		Icon:        "⚡",
		Category:    CategoryExplorer,
		Rarity:      RarityCommon,
		Points:      15,
	},
	{
		ID:          "crosslang",
		Name:        "语言大师",
		Description: "使用跨语言分析功能",
		Icon:        "🌐",
		Category:    CategoryExplorer,
		Rarity:      RarityUncommon,
		Points:      25,
	},

	// ===== 精通类成就 =====
	{
		ID:          "container-master",
		Name:        "容器大师",
		Description: "完成所有容器相关 Demo",
		Icon:        "📦",
		Category:    CategoryMaster,
		Rarity:      RarityEpic,
		Points:      80,
	},
	{
		ID:          "web-master",
		Name:        "Web 大师",
		Description: "完成所有 Web 相关 Demo",
		Icon:        "🌍",
		Category:    CategoryMaster,
		Rarity:      RarityEpic,
		Points:      80,
	},
	{
		ID:          "cli-master",
		Name:        "CLI 大师",
		Description: "完成所有 CLI 相关 Demo",
		Icon:        "💻",
		Category:    CategoryMaster,
		Rarity:      RarityEpic,
		Points:      80,
	},
	{
		ID:          "tech-10",
		Name:        "技术收藏家",
		Description: "解锁 10 项技术",
		Icon:        "🔧",
		Category:    CategoryMaster,
		Rarity:      RarityRare,
		Points:      50,
	},

	// ===== 连续类成就 =====
	{
		ID:          "streak-3",
		Name:        "三日打鱼",
		Description: "连续 3 天学习",
		Icon:        "🔥",
		Category:    CategoryStreak,
		Rarity:      RarityUncommon,
		Points:      20,
	},
	{
		ID:          "streak-7",
		Name:        "周周向上",
		Description: "连续 7 天学习",
		Icon:        "🔥",
		Category:    CategoryStreak,
		Rarity:      RarityRare,
		Points:      50,
	},
	{
		ID:          "streak-30",
		Name:        "月度达人",
		Description: "连续 30 天学习",
		Icon:        "🔥",
		Category:    CategoryStreak,
		Rarity:      RarityEpic,
		Points:      150,
	},

	// ===== 特殊成就 =====
	{
		ID:          "night-owl",
		Name:        "夜猫子",
		Description: "在凌晨 2-5 点学习",
		Icon:        "🦉",
		Category:    CategorySpecial,
		Rarity:      RarityUncommon,
		Points:      15,
		Hidden:      true,
	},
	{
		ID:          "early-bird",
		Name:        "早起的鸟儿",
		Description: "在早晨 5-7 点学习",
		Icon:        "🐦",
		Category:    CategorySpecial,
		Rarity:      RarityUncommon,
		Points:      15,
		Hidden:      true,
	},
	{
		ID:          "speedrunner",
		Name:        "速通玩家",
		Description: "在 10 分钟内完成一个 Demo",
		Icon:        "⚡",
		Category:    CategorySpecial,
		Rarity:      RarityRare,
		Points:      30,
		Hidden:      true,
	},
	{
		ID:          "marathon",
		Name:        "马拉松选手",
		Description: "单次学习超过 2 小时",
		Icon:        "🏃",
		Category:    CategorySpecial,
		Rarity:      RarityRare,
		Points:      40,
		Hidden:      true,
	},
	{
		ID:          "perfectionist",
		Name:        "完美主义者",
		Description: "获得 500 成就点数",
		Icon:        "💎",
		Category:    CategorySpecial,
		Rarity:      RarityLegendary,
		Points:      100,
	},
	{
		ID:          "explorer",
		Name:        "全能探险家",
		Description: "使用过所有功能",
		Icon:        "🗺️",
		Category:    CategorySpecial,
		Rarity:      RarityEpic,
		Points:      75,
		Hidden:      true,
	},
}

// GetAchievement 获取成就定义
func GetAchievement(id string) *Achievement {
	for _, a := range AllAchievements {
		if a.ID == id {
			return a
		}
	}
	return nil
}

// GetByCategory 按类别获取成就
func GetByCategory(category Category) []*Achievement {
	var result []*Achievement
	for _, a := range AllAchievements {
		if a.Category == category {
			result = append(result, a)
		}
	}
	return result
}

// GetByRarity 按稀有度获取成就
func GetByRarity(rarity Rarity) []*Achievement {
	var result []*Achievement
	for _, a := range AllAchievements {
		if a.Rarity == rarity {
			result = append(result, a)
		}
	}
	return result
}

// GetTotalPoints 获取所有成就总点数
func GetTotalPoints() int {
	total := 0
	for _, a := range AllAchievements {
		total += a.Points
	}
	return total
}

// GetVisibleAchievements 获取可见成就
func GetVisibleAchievements() []*Achievement {
	var result []*Achievement
	for _, a := range AllAchievements {
		if !a.Hidden {
			result = append(result, a)
		}
	}
	return result
}
