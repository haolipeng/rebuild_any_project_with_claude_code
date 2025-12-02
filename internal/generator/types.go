package generator

// ProjectConfig 项目生成配置
type ProjectConfig struct {
	Name          string            // 项目名称
	Description   string            // 项目描述
	OutputDir     string            // 输出目录
	SelectedTechs []string          // 选择的技术点
	TargetLang    string            // 目标语言 (go)
	TemplateVars  map[string]string // 模板变量
}

// GeneratedProject 生成的项目
type GeneratedProject struct {
	Name        string          // 项目名称
	Path        string          // 项目路径
	Files       []GeneratedFile // 生成的文件列表
	Directories []string        // 创建的目录列表
	NextSteps   []string        // 后续步骤说明
}

// GeneratedFile 生成的文件
type GeneratedFile struct {
	Path        string // 相对路径
	Content     string // 文件内容
	Description string // 文件说明
	IsTemplate  bool   // 是否为模板文件
}

// ProjectTemplate 项目模板
type ProjectTemplate struct {
	ID          string         // 模板 ID
	Name        string         // 模板名称
	Description string         // 模板描述
	RequiredTechs []string     // 必需的技术点
	Files       []FileTemplate // 文件模板
	Directories []string       // 目录结构
}

// FileTemplate 文件模板
type FileTemplate struct {
	Path     string // 相对路径 (支持模板变量)
	Template string // 模板内容
	Desc     string // 文件说明
}

// GeneratorResult 生成结果
type GeneratorResult struct {
	Success     bool             // 是否成功
	Project     *GeneratedProject // 生成的项目
	Errors      []string         // 错误列表
	Warnings    []string         // 警告列表
}
