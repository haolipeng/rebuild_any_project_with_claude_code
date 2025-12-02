package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// Generator 项目生成器
type Generator struct {
	templates map[string]*ProjectTemplate
}

// NewGenerator 创建生成器
func NewGenerator() *Generator {
	return &Generator{
		templates: TemplateRegistry,
	}
}

// ListTemplates 列出可用模板
func (g *Generator) ListTemplates() []*ProjectTemplate {
	var templates []*ProjectTemplate
	for _, t := range g.templates {
		templates = append(templates, t)
	}
	return templates
}

// GetTemplate 获取模板
func (g *Generator) GetTemplate(id string) *ProjectTemplate {
	return g.templates[id]
}

// Generate 生成项目
func (g *Generator) Generate(config *ProjectConfig) (*GeneratorResult, error) {
	result := &GeneratorResult{
		Success:  false,
		Errors:   make([]string, 0),
		Warnings: make([]string, 0),
	}

	// 选择模板
	tmpl := g.selectTemplate(config.SelectedTechs)
	if tmpl == nil {
		result.Errors = append(result.Errors, "no matching template found for selected technologies")
		return result, fmt.Errorf("no matching template")
	}

	// 准备模板变量
	vars := g.prepareVars(config, tmpl)

	// 创建输出目录
	outputDir := filepath.Join(config.OutputDir, config.Name)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to create output directory: %v", err))
		return result, err
	}

	// 创建目录结构
	for _, dir := range tmpl.Directories {
		dirPath := filepath.Join(outputDir, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to create directory %s: %v", dir, err))
		}
	}

	// 生成文件
	project := &GeneratedProject{
		Name:        config.Name,
		Path:        outputDir,
		Files:       make([]GeneratedFile, 0),
		Directories: tmpl.Directories,
		NextSteps:   g.generateNextSteps(tmpl),
	}

	for _, fileTmpl := range tmpl.Files {
		content, err := g.renderTemplate(fileTmpl.Template, vars)
		if err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to render %s: %v", fileTmpl.Path, err))
			continue
		}

		// 渲染文件路径中的变量
		filePath, _ := g.renderTemplate(fileTmpl.Path, vars)
		fullPath := filepath.Join(outputDir, filePath)

		// 确保父目录存在
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to create parent dir for %s: %v", filePath, err))
			continue
		}

		// 写入文件
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("failed to write %s: %v", filePath, err))
			continue
		}

		project.Files = append(project.Files, GeneratedFile{
			Path:        filePath,
			Content:     content,
			Description: fileTmpl.Desc,
		})
	}

	result.Success = true
	result.Project = project

	return result, nil
}

// selectTemplate 根据选择的技术点选择模板
func (g *Generator) selectTemplate(selectedTechs []string) *ProjectTemplate {
	techSet := make(map[string]bool)
	for _, t := range selectedTechs {
		techSet[t] = true
	}

	// 查找匹配的模板
	for _, tmpl := range g.templates {
		matched := true
		for _, required := range tmpl.RequiredTechs {
			// 检查是否包含必需的技术（部分匹配）
			found := false
			for tech := range techSet {
				if strings.Contains(strings.ToLower(tech), strings.ToLower(required)) {
					found = true
					break
				}
			}
			if !found {
				matched = false
				break
			}
		}
		if matched {
			return tmpl
		}
	}

	// 如果没有完全匹配，返回第一个模板作为默认
	for _, tmpl := range g.templates {
		return tmpl
	}

	return nil
}

// prepareVars 准备模板变量
func (g *Generator) prepareVars(config *ProjectConfig, tmpl *ProjectTemplate) map[string]string {
	vars := make(map[string]string)

	// 基础变量
	vars["ProjectName"] = config.Name
	vars["Description"] = config.Description
	vars["PackageName"] = sanitizePackageName(config.Name)

	// 复制用户自定义变量
	for k, v := range config.TemplateVars {
		vars[k] = v
	}

	return vars
}

// renderTemplate 渲染模板
func (g *Generator) renderTemplate(tmplStr string, vars map[string]string) (string, error) {
	tmpl, err := template.New("").Parse(tmplStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vars); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// generateNextSteps 生成后续步骤
func (g *Generator) generateNextSteps(tmpl *ProjectTemplate) []string {
	steps := []string{
		"进入项目目录",
		"运行 go mod tidy 安装依赖",
		"阅读代码注释了解实现细节",
		"运行示例程序测试功能",
		"尝试扩展功能练习",
	}
	return steps
}

// sanitizePackageName 清理包名
func sanitizePackageName(name string) string {
	// 移除特殊字符，转换为小写
	result := strings.ToLower(name)
	result = strings.ReplaceAll(result, "-", "")
	result = strings.ReplaceAll(result, "_", "")
	result = strings.ReplaceAll(result, " ", "")
	return result
}

// GenerateFromTemplate 从指定模板生成
func (g *Generator) GenerateFromTemplate(templateID string, config *ProjectConfig) (*GeneratorResult, error) {
	tmpl := g.templates[templateID]
	if tmpl == nil {
		return nil, fmt.Errorf("template not found: %s", templateID)
	}

	// 设置选中的技术为模板要求的技术
	config.SelectedTechs = tmpl.RequiredTechs

	return g.Generate(config)
}
