package analyzer

// ProjectType 项目类型
type ProjectType string

const (
	ProjectTypeWeb       ProjectType = "web"        // Web 框架/应用
	ProjectTypeCLI       ProjectType = "cli"        // ��令行工具
	ProjectTypeLibrary   ProjectType = "library"    // 库/SDK
	ProjectTypeContainer ProjectType = "container"  // 容器相关
	ProjectTypeDatabase  ProjectType = "database"   // 数据库相关
	ProjectTypeNetwork   ProjectType = "network"    // 网络相关
	ProjectTypeUnknown   ProjectType = "unknown"    // 未知类型
)

// Language 编程语言
type Language string

const (
	LangGo         Language = "go"
	LangPython     Language = "python"
	LangJavaScript Language = "javascript"
	LangTypeScript Language = "typescript"
	LangJava       Language = "java"
	LangC          Language = "c"
	LangCpp        Language = "cpp"
	LangRust       Language = "rust"
	LangUnknown    Language = "unknown"
)

// Project 项目信息
type Project struct {
	Name         string            `json:"name"`
	Path         string            `json:"path"`
	Language     Language          `json:"language"`
	Type         ProjectType       `json:"type"`
	Description  string            `json:"description"`
	Dependencies []Dependency      `json:"dependencies"`
	Structure    *ProjectStructure `json:"structure"`
	Patterns     []DesignPattern   `json:"patterns"`
}

// Dependency 依赖信息
type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Usage   string `json:"usage"` // 用途描述
}

// ProjectStructure 项目结构
type ProjectStructure struct {
	RootDir     string       `json:"root_dir"`
	Directories []Directory  `json:"directories"`
	EntryPoints []string     `json:"entry_points"` // 入口文件
	ConfigFiles []string     `json:"config_files"` // 配置文件
	TestDirs    []string     `json:"test_dirs"`    // 测试目录
}

// Directory 目录信息
type Directory struct {
	Path        string   `json:"path"`
	Purpose     string   `json:"purpose"`     // 目录用途
	Files       []string `json:"files"`
	Importance  int      `json:"importance"`  // 重要程度 1-5
}

// DesignPattern 设计模式
type DesignPattern struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`    // creational, structural, behavioral
	Description string   `json:"description"`
	Files       []string `json:"files"`       // 相关文件
	CodeSnippet string   `json:"code_snippet"`
}

// AnalysisResult 分析结果
type AnalysisResult struct {
	Project       *Project          `json:"project"`
	CoreModules   []CoreModule      `json:"core_modules"`
	Technologies  []Technology      `json:"technologies"`
	Complexity    int               `json:"complexity"`    // 复杂度 1-10
	Suggestions   []string          `json:"suggestions"`
}

// CoreModule 核心模块
type CoreModule struct {
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	Description string   `json:"description"`
	Files       []string `json:"files"`
	Importance  int      `json:"importance"` // 1-5
}

// Technology 使用的技术
type Technology struct {
	Name        string `json:"name"`
	Category    string `json:"category"`    // framework, library, pattern, concept
	Description string `json:"description"`
	LearnMore   string `json:"learn_more"`  // 学习资源链接
}
