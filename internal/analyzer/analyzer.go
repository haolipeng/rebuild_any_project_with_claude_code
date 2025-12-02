package analyzer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Analyzer 项目分析器
type Analyzer struct {
	detector *Detector
}

// NewAnalyzer 创建分析器
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		detector: NewDetector(),
	}
}

// Analyze 完整分析项目
func (a *Analyzer) Analyze(projectPath string) (*AnalysisResult, error) {
	// 检查路径是否存在
	if _, err := os.Stat(projectPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("project path does not exist: %s", projectPath)
	}

	// 检测语言
	lang := a.detector.DetectLanguage(projectPath)
	if lang == LangUnknown {
		return nil, fmt.Errorf("unable to detect project language")
	}

	// 检测项目类型
	ptype := a.detector.DetectProjectType(projectPath, lang)

	// 检测依赖
	deps := a.detector.DetectDependencies(projectPath, lang)

	// 分析项目结构
	structure := a.analyzeStructure(projectPath)

	// 识别设计模式
	patterns := a.identifyPatterns(projectPath, lang)

	// 构建项目信息
	project := &Project{
		Name:         filepath.Base(projectPath),
		Path:         projectPath,
		Language:     lang,
		Type:         ptype,
		Dependencies: deps,
		Structure:    structure,
		Patterns:     patterns,
	}

	// 识别核心模块
	coreModules := a.identifyCoreModules(projectPath, lang, ptype)

	// 提取技术点
	technologies := a.extractTechnologies(project)

	// 计算复杂度
	complexity := a.calculateComplexity(project)

	// 生成建议
	suggestions := a.generateSuggestions(project)

	return &AnalysisResult{
		Project:      project,
		CoreModules:  coreModules,
		Technologies: technologies,
		Complexity:   complexity,
		Suggestions:  suggestions,
	}, nil
}

// analyzeStructure 分析项目结构
func (a *Analyzer) analyzeStructure(projectPath string) *ProjectStructure {
	structure := &ProjectStructure{
		RootDir: projectPath,
	}

	var dirs []Directory
	var entryPoints []string
	var configFiles []string
	var testDirs []string

	// 配置文件模式
	configPatterns := []string{
		"*.json", "*.yaml", "*.yml", "*.toml", "*.ini", "*.conf",
		"Makefile", "Dockerfile", "docker-compose*",
	}

	// 入口文件模式
	entryPatterns := map[Language][]string{
		LangGo:         {"main.go", "cmd/*/main.go"},
		LangPython:     {"main.py", "__main__.py", "app.py", "run.py"},
		LangJavaScript: {"index.js", "app.js", "server.js", "main.js"},
		LangTypeScript: {"index.ts", "app.ts", "server.ts", "main.ts"},
		LangJava:       {"Main.java", "Application.java"},
	}

	filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		relPath, _ := filepath.Rel(projectPath, path)

		// 跳过隐藏目录和常见忽略目录
		if info.IsDir() {
			name := info.Name()
			if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "__pycache__" {
				return filepath.SkipDir
			}

			// 检测测试目录
			if strings.Contains(strings.ToLower(name), "test") {
				testDirs = append(testDirs, relPath)
			}

			// 记录目录
			purpose := a.inferDirectoryPurpose(name)
			dirs = append(dirs, Directory{
				Path:       relPath,
				Purpose:    purpose,
				Importance: a.inferDirectoryImportance(name),
			})
		} else {
			// 检测配置文件
			for _, pattern := range configPatterns {
				if matched, _ := filepath.Match(pattern, info.Name()); matched {
					configFiles = append(configFiles, relPath)
					break
				}
			}

			// 检测入口文件
			lang := a.detector.DetectLanguage(projectPath)
			if patterns, ok := entryPatterns[lang]; ok {
				for _, pattern := range patterns {
					if matched, _ := filepath.Match(pattern, relPath); matched {
						entryPoints = append(entryPoints, relPath)
						break
					}
				}
			}
		}

		return nil
	})

	structure.Directories = dirs
	structure.EntryPoints = entryPoints
	structure.ConfigFiles = configFiles
	structure.TestDirs = testDirs

	return structure
}

// inferDirectoryPurpose 推断目录用途
func (a *Analyzer) inferDirectoryPurpose(name string) string {
	purposes := map[string]string{
		"cmd":         "命令行入口",
		"internal":    "内部包",
		"pkg":         "公共包",
		"api":         "API 定义",
		"handlers":    "请求处理器",
		"controllers": "控制器",
		"models":      "数据模型",
		"views":       "视图层",
		"templates":   "模板文件",
		"static":      "静态资源",
		"public":      "公共资源",
		"config":      "配置",
		"scripts":     "脚本",
		"docs":        "文档",
		"test":        "测试",
		"tests":       "测试",
		"utils":       "工具函数",
		"helpers":     "辅助函数",
		"middleware":  "中间件",
		"services":    "服务层",
		"repository":  "数据仓库",
		"lib":         "库代码",
		"src":         "源代码",
	}

	lowerName := strings.ToLower(name)
	if purpose, ok := purposes[lowerName]; ok {
		return purpose
	}
	return "未知"
}

// inferDirectoryImportance 推断目录重要程度
func (a *Analyzer) inferDirectoryImportance(name string) int {
	highImportance := []string{"cmd", "internal", "pkg", "src", "lib", "core", "engine"}
	mediumImportance := []string{"api", "handlers", "controllers", "models", "services"}
	lowImportance := []string{"docs", "test", "tests", "scripts", "static", "public"}

	lowerName := strings.ToLower(name)

	for _, dir := range highImportance {
		if lowerName == dir {
			return 5
		}
	}
	for _, dir := range mediumImportance {
		if lowerName == dir {
			return 3
		}
	}
	for _, dir := range lowImportance {
		if lowerName == dir {
			return 1
		}
	}

	return 2
}

// identifyPatterns 识别设计模式
func (a *Analyzer) identifyPatterns(projectPath string, lang Language) []DesignPattern {
	var patterns []DesignPattern

	// 简化实现：基于目录和文件名称识别常见模式
	patternIndicators := map[string]DesignPattern{
		"factory": {
			Name:        "工厂模式",
			Category:    "creational",
			Description: "用于创建对象的工厂方法",
		},
		"singleton": {
			Name:        "单例模式",
			Category:    "creational",
			Description: "确保类只有一个实例",
		},
		"middleware": {
			Name:        "中间件模式",
			Category:    "behavioral",
			Description: "请求处理链",
		},
		"repository": {
			Name:        "仓库模式",
			Category:    "structural",
			Description: "数据访问抽象层",
		},
		"observer": {
			Name:        "观察者模式",
			Category:    "behavioral",
			Description: "事件订阅/发布",
		},
	}

	filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		name := strings.ToLower(info.Name())
		for indicator, pattern := range patternIndicators {
			if strings.Contains(name, indicator) {
				relPath, _ := filepath.Rel(projectPath, path)
				p := pattern
				p.Files = append(p.Files, relPath)
				patterns = append(patterns, p)
			}
		}

		return nil
	})

	return patterns
}

// identifyCoreModules 识别核心模块
func (a *Analyzer) identifyCoreModules(projectPath string, lang Language, ptype ProjectType) []CoreModule {
	var modules []CoreModule

	// 基于项目类型识别核心模块
	corePatterns := map[ProjectType][]string{
		ProjectTypeWeb: {
			"router", "route", "handler", "controller", "middleware",
			"server", "http", "api",
		},
		ProjectTypeCLI: {
			"cmd", "command", "cli", "flag", "args",
		},
		ProjectTypeContainer: {
			"runtime", "container", "namespace", "cgroup", "image",
			"network", "storage",
		},
		ProjectTypeDatabase: {
			"engine", "storage", "index", "query", "transaction",
			"buffer", "page", "log",
		},
	}

	patterns := corePatterns[ptype]
	if patterns == nil {
		patterns = []string{"core", "main", "engine", "lib"}
	}

	filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || !info.IsDir() {
			return nil
		}

		name := strings.ToLower(info.Name())
		for _, pattern := range patterns {
			if strings.Contains(name, pattern) {
				relPath, _ := filepath.Rel(projectPath, path)
				modules = append(modules, CoreModule{
					Name:        info.Name(),
					Path:        relPath,
					Description: a.inferDirectoryPurpose(info.Name()),
					Importance:  a.inferDirectoryImportance(info.Name()),
				})
				break
			}
		}

		return nil
	})

	return modules
}

// extractTechnologies 提取技术点
func (a *Analyzer) extractTechnologies(project *Project) []Technology {
	var techs []Technology

	// 根据依赖推断技术
	for _, dep := range project.Dependencies {
		tech := a.inferTechnologyFromDep(dep, project.Language)
		if tech != nil {
			techs = append(techs, *tech)
		}
	}

	// 根据项目类型添加通用技术
	switch project.Type {
	case ProjectTypeWeb:
		techs = append(techs, Technology{
			Name:        "HTTP 服务器",
			Category:    "concept",
			Description: "处理 HTTP 请求和响应",
		})
	case ProjectTypeContainer:
		techs = append(techs, Technology{
			Name:        "Linux Namespace",
			Category:    "concept",
			Description: "进程隔离技术",
		})
		techs = append(techs, Technology{
			Name:        "Cgroups",
			Category:    "concept",
			Description: "资源限制技术",
		})
	}

	return techs
}

// inferTechnologyFromDep 从依赖推断技术
func (a *Analyzer) inferTechnologyFromDep(dep Dependency, lang Language) *Technology {
	// 常见依赖到技术的映射
	depTechMap := map[string]Technology{
		// Go
		"github.com/gin-gonic/gin": {Name: "Gin Web 框架", Category: "framework"},
		"github.com/gorilla/mux":   {Name: "Gorilla Mux 路由", Category: "library"},
		"github.com/spf13/cobra":   {Name: "Cobra CLI 框架", Category: "framework"},
		// Python
		"flask":   {Name: "Flask Web 框架", Category: "framework"},
		"django":  {Name: "Django Web 框架", Category: "framework"},
		"fastapi": {Name: "FastAPI Web 框架", Category: "framework"},
		"click":   {Name: "Click CLI 框架", Category: "library"},
		// Node.js
		"express": {Name: "Express Web 框架", Category: "framework"},
		"koa":     {Name: "Koa Web 框架", Category: "framework"},
	}

	if tech, ok := depTechMap[dep.Name]; ok {
		return &tech
	}

	return nil
}

// calculateComplexity 计算项目复杂度
func (a *Analyzer) calculateComplexity(project *Project) int {
	score := 0

	// 基于依赖数量
	score += len(project.Dependencies) / 5

	// 基于目录数量
	if project.Structure != nil {
		score += len(project.Structure.Directories) / 10
	}

	// 基于设计模式数量
	score += len(project.Patterns)

	// 限制在 1-10 之间
	if score < 1 {
		score = 1
	}
	if score > 10 {
		score = 10
	}

	return score
}

// generateSuggestions 生成学习建议
func (a *Analyzer) generateSuggestions(project *Project) []string {
	var suggestions []string

	suggestions = append(suggestions, fmt.Sprintf("该项目使用 %s 语言开发", project.Language))

	if project.Type != ProjectTypeUnknown {
		suggestions = append(suggestions, fmt.Sprintf("这是一个 %s 类型的项目", project.Type))
	}

	if len(project.Dependencies) > 0 {
		suggestions = append(suggestions, fmt.Sprintf("项目有 %d 个依赖，建议先了解核心依赖的用途", len(project.Dependencies)))
	}

	if len(project.Patterns) > 0 {
		suggestions = append(suggestions, "项目使用了一些常见设计模式，理解这些模式有助于学习")
	}

	return suggestions
}
