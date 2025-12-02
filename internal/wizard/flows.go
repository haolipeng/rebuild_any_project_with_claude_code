package wizard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rebuild-any-project/rebuild/internal/analyzer"
	"github.com/rebuild-any-project/rebuild/internal/crosslang"
	"github.com/rebuild-any-project/rebuild/internal/extractor"
	"github.com/rebuild-any-project/rebuild/internal/generator"
	"github.com/rebuild-any-project/rebuild/internal/output"
)

// AnalyzeFlow 分析流程向导
type AnalyzeFlow struct {
	wizard *Wizard
}

// NewAnalyzeFlow 创建分析流程
func NewAnalyzeFlow() *AnalyzeFlow {
	return &AnalyzeFlow{
		wizard: New(),
	}
}

// Run 运行分析向导
func (f *AnalyzeFlow) Run() error {
	f.wizard.PrintHeader("项目分析向导")

	// 步骤 1: 选择分析模式
	f.wizard.PrintStep(1, 4, "选择分析模式")

	mode := f.wizard.Select("请选择要执行的操作", []Option{
		{Key: "analyze", Label: "项目分析", Desc: "分析项目结构、技术栈和依赖"},
		{Key: "crosslang", Label: "跨语言分析", Desc: "分析如何将项目迁移到其他语言"},
		{Key: "extract", Label: "技术提取", Desc: "提取核心技术点和学习路径"},
		{Key: "all", Label: "完整分析", Desc: "执行以上全部分析"},
	})

	// 步骤 2: 输入项目路径
	f.wizard.PrintStep(2, 4, "指定项目路径")

	projectPath := f.wizard.Ask("项目路径 (本地路径或 GitHub URL)", ".")

	// 验证路径
	if !analyzer.IsRemoteURL(projectPath) {
		if _, err := os.Stat(projectPath); os.IsNotExist(err) {
			f.wizard.PrintError(fmt.Sprintf("路径不存在: %s", projectPath))
			return err
		}
	}

	// 步骤 3: 跨语言分析的目标语言
	var targetLang string
	if mode.Key == "crosslang" || mode.Key == "all" {
		f.wizard.PrintStep(3, 4, "选择目标语言")

		lang := f.wizard.Select("目标编程语言", []Option{
			{Key: "go", Label: "Go", Desc: "高性能、简洁的系统编程语言"},
			{Key: "rust", Label: "Rust", Desc: "内存安全的系统编程语言"},
			{Key: "python", Label: "Python", Desc: "易学易用的脚本语言"},
			{Key: "javascript", Label: "JavaScript", Desc: "Web 开发首选"},
		})
		targetLang = lang.Key
	}

	// 步骤 4: 确认执行
	f.wizard.PrintStep(4, 4, "确认执行")

	f.wizard.PrintSeparator()
	fmt.Printf("  分析模式: %s%s%s\n", output.BrightGreen, mode.Label, output.Reset)
	fmt.Printf("  项目路径: %s%s%s\n", output.BrightGreen, projectPath, output.Reset)
	if targetLang != "" {
		fmt.Printf("  目标语言: %s%s%s\n", output.BrightGreen, targetLang, output.Reset)
	}
	f.wizard.PrintSeparator()

	if !f.wizard.Confirm("确认开始分析?", true) {
		f.wizard.PrintInfo("已取消")
		return nil
	}

	fmt.Println()

	// 执行分析
	return f.execute(mode.Key, projectPath, targetLang)
}

// execute 执行分析
func (f *AnalyzeFlow) execute(mode, projectPath, targetLang string) error {
	// 处理远程 URL
	if analyzer.IsRemoteURL(projectPath) {
		fmt.Printf("%s正在克隆远程项目...%s\n", output.Dim, output.Reset)
		remote := analyzer.NewRemoteProject("")
		localPath, err := remote.Clone(projectPath)
		if err != nil {
			f.wizard.PrintError(fmt.Sprintf("克隆失败: %v", err))
			return err
		}
		f.wizard.PrintSuccess(fmt.Sprintf("已克隆到: %s", localPath))
		projectPath = localPath
	}

	// 创建进度
	progress := output.NewAnalysisProgress(filepath.Base(projectPath))
	progress.RenderHeader()
	progress.Start()

	// 分析项目
	a := analyzer.NewAnalyzer()

	steps := []string{"检测项目语言", "检测项目类型", "分析依赖关系", "分析项目结构", "识别设计模式"}
	for i, step := range steps {
		progress.UpdateWithMessage(step)
		time.Sleep(80 * time.Millisecond)
		progress.Done(step)
		if i < len(steps)-1 {
			time.Sleep(30 * time.Millisecond)
		}
	}

	result, err := a.Analyze(projectPath)
	if err != nil {
		progress.Error(fmt.Sprintf("分析失败: %v", err))
		progress.Complete()
		return err
	}

	progress.Done("生成分析报告")
	progress.Complete()
	progress.RenderSummary()

	// 显示结果
	f.showAnalysisResult(result)

	// 跨语言分析
	if mode == "crosslang" || mode == "all" {
		fmt.Println()
		f.wizard.PrintInfo("开始跨语言分析...")

		cla := crosslang.NewCrossLangAnalyzer()
		report, err := cla.Analyze(result.Project, analyzer.Language(targetLang))
		if err != nil {
			f.wizard.PrintError(fmt.Sprintf("跨语言分析失败: %v", err))
		} else {
			f.showCrossLangResult(report)
		}
	}

	// 技术提取
	if mode == "extract" || mode == "all" {
		fmt.Println()
		f.wizard.PrintInfo("开始提取核心技术...")

		e := extractor.NewExtractor()
		extraction, err := e.Extract(result)
		if err != nil {
			f.wizard.PrintError(fmt.Sprintf("提取失败: %v", err))
		} else {
			f.showExtractionResult(extraction)
		}
	}

	// 询问后续操作
	fmt.Println()
	if f.wizard.Confirm("是否启动 TUI 界面进行学习?", false) {
		fmt.Printf("\n%s提示: 运行 'rebuild tui' 启动界面%s\n", output.Dim, output.Reset)
	}

	return nil
}

// showAnalysisResult 显示分析结果
func (f *AnalyzeFlow) showAnalysisResult(result *analyzer.AnalysisResult) {
	fmt.Println()
	output.PrintHeader("分析结果")

	// 基本信息表格
	fmt.Printf("  %-12s %s%s%s\n", "项目名称:", output.BrightWhite, result.Project.Name, output.Reset)
	fmt.Printf("  %-12s %s%s%s\n", "编程语言:", output.BrightGreen, result.Project.Language, output.Reset)
	fmt.Printf("  %-12s %s%s%s\n", "项目类型:", output.BrightBlue, result.Project.Type, output.Reset)
	fmt.Printf("  %-12s %s%d/10%s\n", "复杂度:", output.BrightYellow, result.Complexity, output.Reset)

	// 依赖
	if len(result.Project.Dependencies) > 0 {
		fmt.Println()
		output.PrintSubHeader(fmt.Sprintf("依赖 (%d 个)", len(result.Project.Dependencies)))
		count := min(8, len(result.Project.Dependencies))
		for _, dep := range result.Project.Dependencies[:count] {
			fmt.Printf("    %s•%s %s %s%s%s\n",
				output.Dim, output.Reset,
				dep.Name,
				output.Dim, dep.Version, output.Reset)
		}
		if len(result.Project.Dependencies) > count {
			fmt.Printf("    %s... 还有 %d 个依赖%s\n",
				output.Dim, len(result.Project.Dependencies)-count, output.Reset)
		}
	}

	// 核心模块
	if len(result.CoreModules) > 0 {
		fmt.Println()
		output.PrintSubHeader("核心模块")
		for _, mod := range result.CoreModules {
			fmt.Printf("    %s•%s %s%s%s - %s\n",
				output.Dim, output.Reset,
				output.BrightCyan, mod.Name, output.Reset,
				mod.Description)
		}
	}

	// 建议
	if len(result.Suggestions) > 0 {
		fmt.Println()
		output.PrintSubHeader("学习建议")
		for _, sug := range result.Suggestions {
			fmt.Printf("    %s💡%s %s\n", output.BrightYellow, output.Reset, sug)
		}
	}
}

// showCrossLangResult 显示跨语言分析结果
func (f *AnalyzeFlow) showCrossLangResult(report *crosslang.CrossLangReport) {
	fmt.Println()
	output.PrintHeader("跨语言分析")

	fmt.Println(report.Summary)

	if len(report.LibraryMappings) > 0 {
		fmt.Println()
		output.PrintSubHeader("库映射建议")
		for _, lib := range report.LibraryMappings {
			fmt.Printf("    %s%s%s → %s%s%s\n",
				output.BrightRed, lib.SourceLib, output.Reset,
				output.BrightGreen, lib.Recommended, output.Reset)
			if lib.Notes != "" {
				fmt.Printf("      %s%s%s\n", output.Dim, lib.Notes, output.Reset)
			}
		}
	}

	if len(report.Pitfalls) > 0 {
		fmt.Println()
		output.PrintSubHeader("潜在陷阱")
		for _, p := range report.Pitfalls {
			severity := strings.Repeat("⚠", p.Severity)
			fmt.Printf("    %s%s%s %s\n", output.BrightYellow, severity, output.Reset, p.Name)
			fmt.Printf("      %s%s%s\n", output.Dim, p.Advice, output.Reset)
		}
	}
}

// showExtractionResult 显示技术提取结果
func (f *AnalyzeFlow) showExtractionResult(extraction *extractor.ExtractionResult) {
	fmt.Println()
	output.PrintHeader("核心技术提取")

	fmt.Printf("  发现 %s%d%s 个核心技术点\n", output.BrightGreen, len(extraction.Technologies), output.Reset)
	fmt.Printf("  预计总学习时间: %s%d%s 分钟\n", output.BrightYellow, extraction.TotalTime, output.Reset)

	fmt.Println()
	output.PrintSubHeader("技术列表")

	for i, tech := range extraction.Technologies {
		stars := strings.Repeat("⭐", tech.Difficulty)
		fmt.Printf("    %s%d.%s %s%s%s %s\n",
			output.Dim, i+1, output.Reset,
			output.BrightCyan, tech.Name, output.Reset,
			stars)
		fmt.Printf("       %s%s%s\n", output.Dim, tech.Description, output.Reset)
		fmt.Printf("       预计: %d 分钟 | 类别: %s\n", tech.EstimatedMin, tech.Category)
	}

	if len(extraction.LearningPath) > 0 {
		fmt.Println()
		output.PrintSubHeader("推荐学习顺序")
		for i, id := range extraction.LearningPath {
			fmt.Printf("    %s%d.%s %s\n", output.BrightGreen, i+1, output.Reset, id)
		}
	}
}

// GenerateFlow 生成项目流程向导
type GenerateFlow struct {
	wizard *Wizard
}

// NewGenerateFlow 创建生成流程
func NewGenerateFlow() *GenerateFlow {
	return &GenerateFlow{
		wizard: New(),
	}
}

// Run 运行生成向导
func (f *GenerateFlow) Run() error {
	f.wizard.PrintHeader("项目生成向导")

	g := generator.NewGenerator()
	templates := g.ListTemplates()

	// 步骤 1: 选择模板
	f.wizard.PrintStep(1, 4, "选择项目模板")

	var options []Option
	for _, t := range templates {
		options = append(options, Option{
			Key:   t.ID,
			Label: t.Name,
			Desc:  t.Description,
		})
	}

	selected := f.wizard.Select("请选择项目模板", options)

	// 步骤 2: 项目名称
	f.wizard.PrintStep(2, 4, "设置项目信息")

	projectName := f.wizard.AskRequired("项目名称")
	projectDesc := f.wizard.Ask("项目描述", fmt.Sprintf("基于 %s 的学习项目", selected.Label))

	// 步骤 3: 输出目录
	f.wizard.PrintStep(3, 4, "选择输出位置")

	outputDir := f.wizard.Ask("输出目录", ".")

	// 验证目录
	targetPath := filepath.Join(outputDir, projectName)
	if _, err := os.Stat(targetPath); err == nil {
		if !f.wizard.Confirm(fmt.Sprintf("目录 '%s' 已存在，是否覆盖?", targetPath), false) {
			f.wizard.PrintInfo("已取消")
			return nil
		}
	}

	// 步骤 4: 确认
	f.wizard.PrintStep(4, 4, "确认生成")

	f.wizard.PrintSeparator()
	fmt.Printf("  模板: %s%s%s\n", output.BrightGreen, selected.Label, output.Reset)
	fmt.Printf("  名称: %s%s%s\n", output.BrightGreen, projectName, output.Reset)
	fmt.Printf("  描述: %s%s%s\n", output.BrightGreen, projectDesc, output.Reset)
	fmt.Printf("  路径: %s%s%s\n", output.BrightGreen, targetPath, output.Reset)
	f.wizard.PrintSeparator()

	if !f.wizard.Confirm("确认生成项目?", true) {
		f.wizard.PrintInfo("已取消")
		return nil
	}

	fmt.Println()

	// 执行生成
	progress := output.NewTaskProgress([]string{
		"创建目录结构",
		"生成项目文件",
		"初始化配置",
	})

	progress.Start()

	progress.UpdateWithMessage("创建目录结构")
	time.Sleep(100 * time.Millisecond)
	progress.Done("创建目录结构")

	progress.UpdateWithMessage("生成项目文件")

	config := &generator.ProjectConfig{
		Name:        projectName,
		Description: projectDesc,
		OutputDir:   outputDir,
		TargetLang:  "go",
	}

	result, err := g.GenerateFromTemplate(selected.Key, config)
	if err != nil {
		progress.Error(fmt.Sprintf("生成失败: %v", err))
		progress.Complete()
		return err
	}

	progress.Done("生成项目文件")

	progress.UpdateWithMessage("初始化配置")
	time.Sleep(80 * time.Millisecond)
	progress.Done("初始化配置")

	progress.Complete()

	// 显示结果
	if result.Success {
		f.wizard.PrintSuccess("项目生成成功!")

		fmt.Println()
		output.PrintSubHeader("生成的文件")
		for _, file := range result.Project.Files {
			fmt.Printf("    %s📄%s %s\n", output.Dim, output.Reset, file.Path)
		}

		fmt.Println()
		output.PrintSubHeader("后续步骤")
		for i, step := range result.Project.NextSteps {
			fmt.Printf("    %s%d.%s %s\n", output.BrightGreen, i+1, output.Reset, step)
		}

		fmt.Println()
		fmt.Printf("  %s运行以下命令开始:%s\n", output.Dim, output.Reset)
		fmt.Printf("    %scd %s%s\n", output.BrightCyan, result.Project.Path, output.Reset)
	} else {
		f.wizard.PrintError("生成失败:")
		for _, e := range result.Errors {
			fmt.Printf("    %s• %s%s\n", output.BrightRed, e, output.Reset)
		}
	}

	return nil
}

// MainFlow 主向导入口
type MainFlow struct {
	wizard *Wizard
}

// NewMainFlow 创建主流程
func NewMainFlow() *MainFlow {
	return &MainFlow{
		wizard: New(),
	}
}

// Run 运行主向导
func (f *MainFlow) Run() error {
	f.wizard.PrintHeader("Rebuild 交互式向导")

	mode := f.wizard.Select("请选择要执行的操作", []Option{
		{Key: "analyze", Label: "分析项目", Desc: "分析开源项目的结构和技术栈"},
		{Key: "generate", Label: "生成项目", Desc: "从模板生成学习项目"},
		{Key: "demo", Label: "开始学习", Desc: "启动 Demo 学习界面"},
		{Key: "help", Label: "帮助", Desc: "查看使用说明"},
	})

	switch mode.Key {
	case "analyze":
		return NewAnalyzeFlow().Run()
	case "generate":
		return NewGenerateFlow().Run()
	case "demo":
		f.wizard.PrintInfo("启动 TUI 界面...")
		fmt.Printf("\n%s提示: 运行 'rebuild tui' 进入学习界面%s\n", output.Dim, output.Reset)
	case "help":
		f.showHelp()
	}

	return nil
}

// showHelp 显示帮助
func (f *MainFlow) showHelp() {
	fmt.Println()
	output.PrintHeader("使用帮助")

	commands := []struct {
		cmd  string
		desc string
	}{
		{"rebuild wizard", "启动交互式向导"},
		{"rebuild analyze <path>", "分析项目结构"},
		{"rebuild crosslang <path> <lang>", "跨语言分析"},
		{"rebuild extract <path>", "提取核心技术"},
		{"rebuild demo list", "列出学习 Demo"},
		{"rebuild demo start <id>", "开始 Demo 学习"},
		{"rebuild generate list", "列出项目模板"},
		{"rebuild generate <id> <name>", "生成项目"},
		{"rebuild tui", "启动 TUI 界面"},
	}

	for _, c := range commands {
		fmt.Printf("  %s%-35s%s %s\n",
			output.BrightCyan, c.cmd, output.Reset, c.desc)
	}

	fmt.Println()
	fmt.Printf("  %s更多信息请访问: https://github.com/rebuild-any-project%s\n",
		output.Dim, output.Reset)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
