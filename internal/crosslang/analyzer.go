package crosslang

import (
	"fmt"
	"strings"

	"github.com/rebuild-any-project/rebuild/internal/analyzer"
)

// CrossLangAnalyzer 跨语言分析器
type CrossLangAnalyzer struct {
	mappingRegistry map[string]*LanguageMapping
}

// NewCrossLangAnalyzer 创建跨语言分析器
func NewCrossLangAnalyzer() *CrossLangAnalyzer {
	a := &CrossLangAnalyzer{
		mappingRegistry: make(map[string]*LanguageMapping),
	}
	a.registerBuiltinMappings()
	return a
}

// registerBuiltinMappings 注册内置映射规则
func (a *CrossLangAnalyzer) registerBuiltinMappings() {
	// Python -> Go
	a.mappingRegistry["python->go"] = &PythonToGoMapping

	// JavaScript -> Go
	a.mappingRegistry["javascript->go"] = &JavaScriptToGoMapping

	// TypeScript -> Go
	a.mappingRegistry["typescript->go"] = &TypeScriptToGoMapping
}

// Analyze 分析跨语言迁移
func (a *CrossLangAnalyzer) Analyze(project *analyzer.Project, targetLang analyzer.Language) (*CrossLangReport, error) {
	key := fmt.Sprintf("%s->%s", project.Language, targetLang)
	mapping, ok := a.mappingRegistry[key]
	if !ok {
		return nil, fmt.Errorf("no mapping found for %s -> %s", project.Language, targetLang)
	}

	report := &CrossLangReport{
		SourceLang: project.Language,
		TargetLang: targetLang,
	}

	// 1. 映射库
	report.LibraryMappings = a.mapLibraries(project.Dependencies, mapping)

	// 2. 映射模式
	report.PatternMappings = a.mapPatterns(project.Patterns, mapping)

	// 3. 获取惯用法映射
	report.IdiomMappings = mapping.Idioms

	// 4. 识别潜在陷阱
	report.Pitfalls = a.identifyPitfalls(project, mapping)

	// 5. 生成建议
	report.Recommendations = a.generateRecommendations(report)

	// 6. 计算难度
	report.Difficulty = a.calculateDifficulty(report)

	// 7. 生成摘要
	report.Summary = a.generateSummary(report)

	return report, nil
}

// mapLibraries 映射库依赖
func (a *CrossLangAnalyzer) mapLibraries(deps []analyzer.Dependency, mapping *LanguageMapping) []LibraryMapping {
	var result []LibraryMapping

	for _, dep := range deps {
		for _, libMap := range mapping.Libraries {
			if strings.Contains(strings.ToLower(dep.Name), strings.ToLower(libMap.SourceLib)) {
				result = append(result, libMap)
				break
			}
		}
	}

	return result
}

// mapPatterns 映射设计模式
func (a *CrossLangAnalyzer) mapPatterns(patterns []analyzer.DesignPattern, mapping *LanguageMapping) []PatternMapping {
	var result []PatternMapping

	// 添加通用模式映射
	result = append(result, mapping.Patterns...)

	return result
}

// identifyPitfalls 识别潜在陷阱
func (a *CrossLangAnalyzer) identifyPitfalls(project *analyzer.Project, mapping *LanguageMapping) []Pitfall {
	var pitfalls []Pitfall

	// 基于项目特征识别陷阱
	switch project.Language {
	case analyzer.LangPython:
		pitfalls = append(pitfalls, Pitfall{
			Name:        "动态类型到静态类型",
			Description: "Python 的动态类型代码需要在 Go 中定义明确的类型",
			Severity:    4,
			Advice:      "先分析 Python 代码中的数据结构，定义对应的 Go struct",
		})

		pitfalls = append(pitfalls, Pitfall{
			Name:        "异常处理机制变化",
			Description: "Python 的 try/except 需要转换为 Go 的 error 返回值",
			Severity:    3,
			Advice:      "习惯 Go 的 if err != nil 模式",
		})

		// 检查是否使用了异步
		for _, dep := range project.Dependencies {
			if strings.Contains(dep.Name, "async") || strings.Contains(dep.Name, "aio") {
				pitfalls = append(pitfalls, Pitfall{
					Name:        "异步模型差异",
					Description: "Python asyncio 与 Go goroutine 并发模型完全不同",
					Severity:    5,
					Advice:      "理解 goroutine 和 channel 的使用方式",
				})
				break
			}
		}

	case analyzer.LangJavaScript, analyzer.LangTypeScript:
		pitfalls = append(pitfalls, Pitfall{
			Name:        "回调/Promise 到 goroutine",
			Description: "JavaScript 的异步回调需要转换为 Go 的并发模式",
			Severity:    4,
			Advice:      "使用 goroutine + channel 替代 Promise",
		})

	case analyzer.LangJava:
		pitfalls = append(pitfalls, Pitfall{
			Name:        "类继承到组合",
			Description: "Java 的类继承体系需要转换为 Go 的组合模式",
			Severity:    3,
			Advice:      "使用 embedding 和 interface 实现类似功能",
		})
	}

	return pitfalls
}

// generateRecommendations 生成迁移建议
func (a *CrossLangAnalyzer) generateRecommendations(report *CrossLangReport) []Recommendation {
	var recs []Recommendation

	// 基于库映射生成建议
	if len(report.LibraryMappings) > 0 {
		recs = append(recs, Recommendation{
			Category:    "dependencies",
			Title:       "先熟悉推荐的 Go 库",
			Description: "在开始迁移前，先了解推荐的 Go 替代库的用法",
			Priority:    5,
		})
	}

	// 基于陷阱生成建议
	for _, pitfall := range report.Pitfalls {
		if pitfall.Severity >= 4 {
			recs = append(recs, Recommendation{
				Category:    "pitfall",
				Title:       fmt.Sprintf("注意: %s", pitfall.Name),
				Description: pitfall.Advice,
				Priority:    pitfall.Severity,
			})
		}
	}

	// 通用建议
	recs = append(recs, Recommendation{
		Category:    "general",
		Title:       "从核心功能开始",
		Description: "先实现项目的核心功能，再逐步添加其他特性",
		Priority:    4,
	})

	recs = append(recs, Recommendation{
		Category:    "general",
		Title:       "编写测试",
		Description: "为每个模块编写测试，确保迁移后功能正确",
		Priority:    3,
	})

	return recs
}

// calculateDifficulty 计算迁移难度
func (a *CrossLangAnalyzer) calculateDifficulty(report *CrossLangReport) int {
	score := 2 // 基础难度

	// 库映射数量
	score += len(report.LibraryMappings) / 2

	// 陷阱严重程度
	for _, p := range report.Pitfalls {
		score += p.Severity / 2
	}

	// 限制在 1-5
	if score < 1 {
		score = 1
	}
	if score > 5 {
		score = 5
	}

	return score
}

// generateSummary 生成摘要
func (a *CrossLangAnalyzer) generateSummary(report *CrossLangReport) string {
	difficultyText := map[int]string{
		1: "简单",
		2: "较简单",
		3: "中等",
		4: "较难",
		5: "困难",
	}

	summary := fmt.Sprintf("从 %s 迁移到 %s 的难度评估: %s (%d/5)\n\n",
		report.SourceLang, report.TargetLang,
		difficultyText[report.Difficulty], report.Difficulty)

	if len(report.LibraryMappings) > 0 {
		summary += fmt.Sprintf("需要替换 %d 个库依赖\n", len(report.LibraryMappings))
	}

	if len(report.Pitfalls) > 0 {
		summary += fmt.Sprintf("有 %d 个潜在陷阱需要注意\n", len(report.Pitfalls))
	}

	return summary
}

// GetSupportedMappings 获取支持的语言映射
func (a *CrossLangAnalyzer) GetSupportedMappings() []string {
	var keys []string
	for k := range a.mappingRegistry {
		keys = append(keys, k)
	}
	return keys
}

// IsSupported 检查是否支持指定的语言映射
func (a *CrossLangAnalyzer) IsSupported(sourceLang, targetLang analyzer.Language) bool {
	key := fmt.Sprintf("%s->%s", sourceLang, targetLang)
	_, ok := a.mappingRegistry[key]
	return ok
}
