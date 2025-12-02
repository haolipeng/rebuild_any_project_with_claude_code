package extractor

// CoreTechnology 核心技术点
type CoreTechnology struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	WhyNeeded    string `json:"why_needed"`
	RealWorldUse string `json:"real_world_use"`
	Order        int    `json:"order"`
	Category     string `json:"category"` // core, advanced, optional
	Difficulty   int    `json:"difficulty"` // 1-5
	EstimatedMin int    `json:"estimated_min"` // 预计学习时间(分钟)
}

// KnowledgePoint 知识点
type KnowledgePoint struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"` // core, advanced, optional
	Description  string   `json:"description"`
	Difficulty   int      `json:"difficulty"` // 1-5
	Dependencies []string `json:"dependencies"`
	RelatedTech  string   `json:"related_tech"` // 关联的技术点 ID
	Unlocked     bool     `json:"unlocked"`
	Files        []string `json:"files"` // 相关源文件
	Concepts     []string `json:"concepts"` // 涉及的编程概念
}

// TechnologyGraph 技术依赖图
type TechnologyGraph struct {
	Nodes []TechNode `json:"nodes"`
	Edges []TechEdge `json:"edges"`
}

// TechNode 技术节点
type TechNode struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// TechEdge 技术边（依赖关系）
type TechEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"` // requires, enhances, related
}

// ExtractionResult 提取结果
type ExtractionResult struct {
	Technologies    []CoreTechnology  `json:"technologies"`
	KnowledgePoints []KnowledgePoint  `json:"knowledge_points"`
	Graph           *TechnologyGraph  `json:"graph"`
	LearningPath    []string          `json:"learning_path"` // 推荐学习顺序
	TotalTime       int               `json:"total_time"`    // 总预计时间(分钟)
}
