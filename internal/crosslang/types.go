package crosslang

import "github.com/rebuild-any-project/rebuild/internal/analyzer"

// LanguageMapping 语言特性映射
type LanguageMapping struct {
	SourceLang analyzer.Language `json:"source_lang"`
	TargetLang analyzer.Language `json:"target_lang"`
	Libraries  []LibraryMapping  `json:"libraries"`
	Patterns   []PatternMapping  `json:"patterns"`
	Idioms     []IdiomMapping    `json:"idioms"`
}

// LibraryMapping 第三方库映射
type LibraryMapping struct {
	SourceLib   string   `json:"source_lib"`
	SourceUsage string   `json:"source_usage"`
	TargetLibs  []string `json:"target_libs"`
	Recommended string   `json:"recommended"`
	Notes       string   `json:"notes"`
	Example     CodeExample `json:"example"`
}

// CodeExample 代码示例对比
type CodeExample struct {
	Source      string `json:"source"`
	Target      string `json:"target"`
	Description string `json:"description"`
}

// PatternMapping 设计模式映射
type PatternMapping struct {
	Name         string `json:"name"`
	SourceImpl   string `json:"source_impl"`
	TargetImpl   string `json:"target_impl"`
	Explanation  string `json:"explanation"`
	CodeExample  string `json:"code_example"`
}

// IdiomMapping 语言惯用法映射
type IdiomMapping struct {
	Category    string `json:"category"`
	SourceIdiom string `json:"source_idiom"`
	TargetIdiom string `json:"target_idiom"`
	Pitfalls    string `json:"pitfalls"`
	Example     CodeExample `json:"example"`
}

// Pitfall 潜在陷阱
type Pitfall struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Severity    int    `json:"severity"` // 1-5
	Advice      string `json:"advice"`
}

// Recommendation 迁移建议
type Recommendation struct {
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    int    `json:"priority"` // 1-5
}

// CrossLangReport 跨语言分析报告
type CrossLangReport struct {
	SourceLang      analyzer.Language   `json:"source_lang"`
	TargetLang      analyzer.Language   `json:"target_lang"`
	LibraryMappings []LibraryMapping    `json:"library_mappings"`
	PatternMappings []PatternMapping    `json:"pattern_mappings"`
	IdiomMappings   []IdiomMapping      `json:"idiom_mappings"`
	Pitfalls        []Pitfall           `json:"pitfalls"`
	Recommendations []Recommendation    `json:"recommendations"`
	Difficulty      int                 `json:"difficulty"` // 1-5
	Summary         string              `json:"summary"`
}

// CrossLangDemo 跨语言 Demo
type CrossLangDemo struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	SourceCode     string   `json:"source_code"`
	TargetCode     string   `json:"target_code"`
	Comparison     string   `json:"comparison"`
	KeyDifferences []string `json:"key_differences"`
}
