package extractor

import (
	"sort"

	"github.com/rebuild-any-project/rebuild/internal/analyzer"
)

// Extractor 核心技术提取器
type Extractor struct {
	techRegistry map[string][]CoreTechnology
}

// NewExtractor 创建提取器
func NewExtractor() *Extractor {
	e := &Extractor{
		techRegistry: make(map[string][]CoreTechnology),
	}
	e.registerBuiltinTechnologies()
	return e
}

// registerBuiltinTechnologies 注册内置技术库
func (e *Extractor) registerBuiltinTechnologies() {
	// 容器技术
	e.techRegistry["container"] = []CoreTechnology{
		{
			ID:           "linux-namespace",
			Name:         "Linux Namespace",
			Description:  "进程隔离技术，让容器拥有独立的进程、网络、文件系统等空间",
			WhyNeeded:    "容器需要与宿主机和其他容器隔离",
			RealWorldUse: "Docker 使用 namespace 实现容器隔离",
			Order:        1,
			Category:     "core",
			Difficulty:   3,
			EstimatedMin: 30,
		},
		{
			ID:           "linux-cgroup",
			Name:         "Linux Cgroups",
			Description:  "资源限制技术，控制容器使用的 CPU、内存等资源",
			WhyNeeded:    "防止单个容器占用过多系统资源",
			RealWorldUse: "Docker 使用 cgroup 限制容器资源",
			Order:        2,
			Category:     "core",
			Difficulty:   3,
			EstimatedMin: 25,
		},
		{
			ID:           "overlay-filesystem",
			Name:         "Union Filesystem",
			Description:  "分层文件系统，实现镜像的分层存储和复用",
			WhyNeeded:    "镜像分层可以节省存储空间，加速构建",
			RealWorldUse: "Docker 使用 OverlayFS 实现镜像分层",
			Order:        3,
			Category:     "core",
			Difficulty:   4,
			EstimatedMin: 35,
		},
		{
			ID:           "network-namespace",
			Name:         "Network Namespace",
			Description:  "网络隔离和虚拟网络",
			WhyNeeded:    "容器需要独立的网络栈和通信能力",
			RealWorldUse: "Docker 的 bridge/host/none 网络模式",
			Order:        4,
			Category:     "advanced",
			Difficulty:   4,
			EstimatedMin: 40,
		},
	}

	// Web 框架技术
	e.techRegistry["web"] = []CoreTechnology{
		{
			ID:           "http-router",
			Name:         "HTTP 路由",
			Description:  "将 HTTP 请求映射到对应的处理函数",
			WhyNeeded:    "Web 应用需要根据 URL 路由到不同处理逻辑",
			RealWorldUse: "Gin/Echo/Express 等框架的路由系统",
			Order:        1,
			Category:     "core",
			Difficulty:   2,
			EstimatedMin: 20,
		},
		{
			ID:           "middleware-chain",
			Name:         "中间件链",
			Description:  "请求处理管道，支持日志、认证、限流等横切关注点",
			WhyNeeded:    "复用通用的请求处理逻辑",
			RealWorldUse: "几乎所有 Web 框架都支持中间件",
			Order:        2,
			Category:     "core",
			Difficulty:   3,
			EstimatedMin: 25,
		},
		{
			ID:           "context-object",
			Name:         "上下文对象",
			Description:  "在请求生命周期内传递数据",
			WhyNeeded:    "在中间件和处理函数之间共享数据",
			RealWorldUse: "Gin.Context / Echo.Context",
			Order:        3,
			Category:     "core",
			Difficulty:   2,
			EstimatedMin: 15,
		},
		{
			ID:           "request-binding",
			Name:         "请求绑定",
			Description:  "将请求参数绑定到结构体",
			WhyNeeded:    "简化参数解析和验证",
			RealWorldUse: "自动解析 JSON/Form/Query 参数",
			Order:        4,
			Category:     "advanced",
			Difficulty:   3,
			EstimatedMin: 20,
		},
	}

	// CLI 工具技术
	e.techRegistry["cli"] = []CoreTechnology{
		{
			ID:           "command-parsing",
			Name:         "命令解析",
			Description:  "解析命令行参数和子命令",
			WhyNeeded:    "CLI 工具需要理解用户输入",
			RealWorldUse: "Cobra/Click 的命令解析",
			Order:        1,
			Category:     "core",
			Difficulty:   2,
			EstimatedMin: 20,
		},
		{
			ID:           "flag-handling",
			Name:         "标志处理",
			Description:  "处理命令行标志和选项",
			WhyNeeded:    "支持 --verbose, -n 等选项",
			RealWorldUse: "pflag / flag 包",
			Order:        2,
			Category:     "core",
			Difficulty:   2,
			EstimatedMin: 15,
		},
		{
			ID:           "interactive-prompt",
			Name:         "交互式提示",
			Description:  "在终端中与用户交互",
			WhyNeeded:    "收集用户输入、确认操作",
			RealWorldUse: "promptui / survey 库",
			Order:        3,
			Category:     "advanced",
			Difficulty:   2,
			EstimatedMin: 20,
		},
	}

	// 数据库技术
	e.techRegistry["database"] = []CoreTechnology{
		{
			ID:           "btree-index",
			Name:         "B+ 树索引",
			Description:  "高效的磁盘数据结构，支持范围查询",
			WhyNeeded:    "数据库需要快速查找和范围扫描",
			RealWorldUse: "MySQL InnoDB / PostgreSQL",
			Order:        1,
			Category:     "core",
			Difficulty:   4,
			EstimatedMin: 45,
		},
		{
			ID:           "wal-log",
			Name:         "WAL 日志",
			Description:  "预写日志，保证数据持久性",
			WhyNeeded:    "崩溃恢复，保证数据不丢失",
			RealWorldUse: "几乎所有数据库都使用 WAL",
			Order:        2,
			Category:     "core",
			Difficulty:   4,
			EstimatedMin: 40,
		},
		{
			ID:           "buffer-pool",
			Name:         "缓冲池",
			Description:  "内存缓存，减少磁盘 IO",
			WhyNeeded:    "提高数据库性能",
			RealWorldUse: "InnoDB Buffer Pool",
			Order:        3,
			Category:     "core",
			Difficulty:   3,
			EstimatedMin: 30,
		},
	}

	// 网络技术
	e.techRegistry["network"] = []CoreTechnology{
		{
			ID:           "tcp-server",
			Name:         "TCP 服务器",
			Description:  "处理 TCP 连接和数据传输",
			WhyNeeded:    "网络通信的基础",
			RealWorldUse: "Redis / MySQL 协议",
			Order:        1,
			Category:     "core",
			Difficulty:   3,
			EstimatedMin: 25,
		},
		{
			ID:           "protocol-parser",
			Name:         "协议解析",
			Description:  "解析自定义或标准协议",
			WhyNeeded:    "理解客户端请求",
			RealWorldUse: "HTTP / Redis 协议解析",
			Order:        2,
			Category:     "core",
			Difficulty:   3,
			EstimatedMin: 30,
		},
		{
			ID:           "connection-pool",
			Name:         "连接池",
			Description:  "复用网络连接",
			WhyNeeded:    "减少连接建立开销",
			RealWorldUse: "数据库连接池",
			Order:        3,
			Category:     "advanced",
			Difficulty:   3,
			EstimatedMin: 25,
		},
	}
}

// Extract 从分析结果中提取核心技术
func (e *Extractor) Extract(result *analyzer.AnalysisResult) (*ExtractionResult, error) {
	// 根据项目类型获取技术列表
	var techs []CoreTechnology
	switch result.Project.Type {
	case analyzer.ProjectTypeContainer:
		techs = e.techRegistry["container"]
	case analyzer.ProjectTypeWeb:
		techs = e.techRegistry["web"]
	case analyzer.ProjectTypeCLI:
		techs = e.techRegistry["cli"]
	case analyzer.ProjectTypeDatabase:
		techs = e.techRegistry["database"]
	case analyzer.ProjectTypeNetwork:
		techs = e.techRegistry["network"]
	default:
		// 通用技术
		techs = e.techRegistry["web"]
	}

	// 根据项目分析结果调整技术列表
	techs = e.adjustTechnologies(techs, result)

	// 生成知识点
	knowledgePoints := e.generateKnowledgePoints(techs)

	// 构建依赖图
	graph := e.buildGraph(techs)

	// 生成学习路径
	learningPath := e.generateLearningPath(techs)

	// 计算总时间
	totalTime := 0
	for _, t := range techs {
		totalTime += t.EstimatedMin
	}

	return &ExtractionResult{
		Technologies:    techs,
		KnowledgePoints: knowledgePoints,
		Graph:           graph,
		LearningPath:    learningPath,
		TotalTime:       totalTime,
	}, nil
}

// adjustTechnologies 根据项目特点调整技术列表
func (e *Extractor) adjustTechnologies(techs []CoreTechnology, result *analyzer.AnalysisResult) []CoreTechnology {
	// 根据项目中识别的技术调整
	for _, tech := range result.Technologies {
		// 如果项目使用了特定技术，可能需要添加相关知识点
		_ = tech
	}

	// 按顺序排序
	sort.Slice(techs, func(i, j int) bool {
		return techs[i].Order < techs[j].Order
	})

	return techs
}

// generateKnowledgePoints 生成知识点列表
func (e *Extractor) generateKnowledgePoints(techs []CoreTechnology) []KnowledgePoint {
	var points []KnowledgePoint

	for _, tech := range techs {
		point := KnowledgePoint{
			ID:          tech.ID,
			Name:        tech.Name,
			Category:    tech.Category,
			Description: tech.Description,
			Difficulty:  tech.Difficulty,
			RelatedTech: tech.ID,
			Unlocked:    false,
		}

		// 设置依赖关系
		if tech.Order > 1 {
			// 简单的顺序依赖
			for _, t := range techs {
				if t.Order == tech.Order-1 {
					point.Dependencies = append(point.Dependencies, t.ID)
				}
			}
		}

		points = append(points, point)
	}

	return points
}

// buildGraph 构建技术依赖图
func (e *Extractor) buildGraph(techs []CoreTechnology) *TechnologyGraph {
	graph := &TechnologyGraph{}

	// 添加节点
	for _, tech := range techs {
		graph.Nodes = append(graph.Nodes, TechNode{
			ID:       tech.ID,
			Name:     tech.Name,
			Category: tech.Category,
		})
	}

	// 添加边（基于顺序依赖）
	for i := 1; i < len(techs); i++ {
		graph.Edges = append(graph.Edges, TechEdge{
			From: techs[i-1].ID,
			To:   techs[i].ID,
			Type: "requires",
		})
	}

	return graph
}

// generateLearningPath 生成学习路径
func (e *Extractor) generateLearningPath(techs []CoreTechnology) []string {
	// 拓扑排序生成学习路径
	var path []string

	// 先添加核心技术
	for _, tech := range techs {
		if tech.Category == "core" {
			path = append(path, tech.ID)
		}
	}

	// 再添加进阶技术
	for _, tech := range techs {
		if tech.Category == "advanced" {
			path = append(path, tech.ID)
		}
	}

	// 最后添加可选技术
	for _, tech := range techs {
		if tech.Category == "optional" {
			path = append(path, tech.ID)
		}
	}

	return path
}

// GetTechnologyByID 根据 ID 获取技术
func (e *Extractor) GetTechnologyByID(id string) *CoreTechnology {
	for _, techs := range e.techRegistry {
		for _, tech := range techs {
			if tech.ID == id {
				return &tech
			}
		}
	}
	return nil
}

// GetAllCategories 获取所有技术分类
func (e *Extractor) GetAllCategories() []string {
	var categories []string
	for cat := range e.techRegistry {
		categories = append(categories, cat)
	}
	return categories
}
