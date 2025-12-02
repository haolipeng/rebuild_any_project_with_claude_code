package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rebuild-any-project/rebuild/internal/achievement"
	"github.com/rebuild-any-project/rebuild/internal/analyzer"
	"github.com/rebuild-any-project/rebuild/internal/crosslang"
	"github.com/rebuild-any-project/rebuild/internal/demo"
	apperrors "github.com/rebuild-any-project/rebuild/internal/errors"
	"github.com/rebuild-any-project/rebuild/internal/extractor"
	"github.com/rebuild-any-project/rebuild/internal/generator"
	"github.com/rebuild-any-project/rebuild/internal/output"
	"github.com/rebuild-any-project/rebuild/internal/tui"
	"github.com/rebuild-any-project/rebuild/internal/version"
	"github.com/rebuild-any-project/rebuild/internal/wizard"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "wizard", "w":
		runWizard(os.Args[2:])

	case "analyze":
		if len(os.Args) < 3 {
			fmt.Println("Usage: rebuild analyze <project-path>")
			os.Exit(1)
		}
		runAnalyze(os.Args[2])

	case "crosslang":
		if len(os.Args) < 4 {
			fmt.Println("Usage: rebuild crosslang <project-path> <target-lang>")
			os.Exit(1)
		}
		runCrossLang(os.Args[2], os.Args[3])

	case "extract":
		if len(os.Args) < 3 {
			fmt.Println("Usage: rebuild extract <project-path>")
			os.Exit(1)
		}
		runExtract(os.Args[2])

	case "demo":
		runDemoCommand(os.Args[2:])

	case "tui", "ui":
		runTUI()

	case "generate", "gen":
		runGenerateCommand(os.Args[2:])

	case "achievement", "ach":
		runAchievementCommand(os.Args[2:])

	case "help", "-h", "--help":
		printUsage()

	case "version", "-v", "--version":
		if len(os.Args) > 2 && os.Args[2] == "-s" {
			version.PrintShort()
		} else {
			version.Print()
		}

	default:
		handleUnknownCommand(command)
	}
}

func printUsage() {
	version.PrintBanner()
	fmt.Println(`
Usage:
  rebuild <command> [arguments]

Commands:
  wizard                      启动交互式向导 (推荐新手使用)
  analyze <path>              分析项目结构和技术栈
  crosslang <path> <lang>     跨语言分析 (目标: go)
  extract <path>              提取核心技术点
  demo list                   列出所有学习 Demo
  demo start <id>             开始一个 Demo
  demo status                 查看学习进度
  generate <template> <name>  生成项目脚手架
  achievement                 查看成就徽章和学习统计
  tui                         启动交互式 TUI 界面
  version                     显示版本信息
  help                        显示帮助信息

Examples:
  rebuild wizard              启动向导，交互式引导操作
  rebuild analyze ./flask
  rebuild crosslang ./flask go
  rebuild extract ./docker
  rebuild demo list
  rebuild demo start linux-namespace
  rebuild generate mini-docker my-container
`)
}

// handleUnknownCommand 处理未知命令
func handleUnknownCommand(command string) {
	// 已知命令列表
	knownCommands := []string{
		"wizard", "w", "analyze", "crosslang", "extract",
		"demo", "tui", "ui", "generate", "gen", "help", "version",
		"achievement", "ach",
	}

	// 查找相似命令
	var suggestions []string
	for _, cmd := range knownCommands {
		if isSimilarCommand(command, cmd) {
			suggestions = append(suggestions, cmd)
		}
	}

	fmt.Println()
	fmt.Printf("  %s✗ 未知命令: %s%s\n", output.BrightRed, command, output.Reset)

	if len(suggestions) > 0 {
		fmt.Printf("\n  %s你是不是要找:%s\n", output.BrightYellow, output.Reset)
		for _, s := range suggestions {
			fmt.Printf("    • rebuild %s%s%s\n", output.BrightCyan, s, output.Reset)
		}
	}

	fmt.Printf("\n  %s运行 'rebuild help' 查看所有可用命令%s\n\n", output.Dim, output.Reset)
	os.Exit(1)
}

// isSimilarCommand 检查命令相似度
func isSimilarCommand(input, cmd string) bool {
	input = strings.ToLower(input)
	cmd = strings.ToLower(cmd)

	// 包含关系
	if strings.Contains(cmd, input) || strings.Contains(input, cmd) {
		return true
	}

	// 前缀匹配
	if len(input) >= 2 && strings.HasPrefix(cmd, input[:2]) {
		return true
	}

	// 编辑距离 <= 2
	if levenshteinDistance(input, cmd) <= 2 {
		return true
	}

	return false
}

// levenshteinDistance 计算编辑距离
func levenshteinDistance(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	matrix := make([][]int, len(a)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(b)+1)
		matrix[i][0] = i
	}
	for j := range matrix[0] {
		matrix[0][j] = j
	}

	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			matrix[i][j] = minOf(
				matrix[i-1][j]+1,
				matrix[i][j-1]+1,
				matrix[i-1][j-1]+cost,
			)
		}
	}

	return matrix[len(a)][len(b)]
}

func minOf(nums ...int) int {
	min := nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
	}
	return min
}

func runWizard(args []string) {
	var flow string
	if len(args) > 0 {
		flow = args[0]
	}

	switch flow {
	case "analyze":
		if err := wizard.NewAnalyzeFlow().Run(); err != nil {
			os.Exit(1)
		}
	case "generate":
		if err := wizard.NewGenerateFlow().Run(); err != nil {
			os.Exit(1)
		}
	default:
		if err := wizard.NewMainFlow().Run(); err != nil {
			os.Exit(1)
		}
	}
}

func runAnalyze(projectPath string) {
	// 检查是否是远程 URL
	if analyzer.IsRemoteURL(projectPath) {
		// 验证 URL 格式
		if err := apperrors.ValidateURL(projectPath); err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				appErr.PrintAndExit(1)
			}
		}

		fmt.Printf("检测到远程项目: %s\n", projectPath)
		fmt.Println("正在克隆...")

		remote := analyzer.NewRemoteProject("")
		localPath, err := remote.Clone(projectPath)
		if err != nil {
			apperrors.HandleGitError(projectPath, err).PrintAndExit(1)
		}
		fmt.Printf("已克隆到: %s\n\n", localPath)
		projectPath = localPath
	} else {
		// 验证本地路径
		if err := apperrors.MustExist(projectPath); err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				appErr.PrintAndExit(1)
			}
		}
	}

	// 创建进度条
	progress := output.NewAnalysisProgress(filepath.Base(projectPath))
	progress.RenderHeader()
	progress.Start()

	// 模拟分析步骤进度
	steps := []string{
		"检测项目语言",
		"检测项目类型",
		"分析依赖关系",
		"分析项目结构",
		"识别设计模式",
		"识别核心模块",
		"提取技术点",
		"计算复杂度",
		"生成学习建议",
	}

	// 开始分析（同时显示进度）
	done := make(chan *analyzer.AnalysisResult)
	errChan := make(chan error)

	a := analyzer.NewAnalyzer()
	go func() {
		result, err := a.Analyze(projectPath)
		if err != nil {
			errChan <- err
			return
		}
		done <- result
	}()

	// 动态显示进度
	stepDuration := 100 * time.Millisecond
	currentStep := 0

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	stepTicker := time.NewTicker(stepDuration)
	defer stepTicker.Stop()

	var result *analyzer.AnalysisResult

analysisLoop:
	for {
		select {
		case result = <-done:
			// 完成剩余步骤
			for i := currentStep; i < len(steps); i++ {
				progress.Done(steps[i])
				time.Sleep(30 * time.Millisecond)
			}
			break analysisLoop
		case err := <-errChan:
			progress.Complete()
			fmt.Printf("分析失败: %v\n", err)
			os.Exit(1)
		case <-stepTicker.C:
			if currentStep < len(steps)-1 {
				progress.Done(steps[currentStep])
				currentStep++
			}
		case <-ticker.C:
			if currentStep < len(steps) {
				progress.UpdateWithMessage(steps[currentStep])
			}
		}
	}

	progress.Complete()
	progress.RenderSummary()

	// 输出结果 - 使用表格化输出
	output.PrintHeader("分析结果")

	// 基本信息使用键值对表格
	kvTable := output.NewKeyValueTable()
	kvTable.Add("项目名称", result.Project.Name)
	kvTable.Add("编程语言", output.BrightGreen+string(result.Project.Language)+output.Reset)
	kvTable.Add("项目类型", output.BrightBlue+string(result.Project.Type)+output.Reset)
	kvTable.Add("复杂度", fmt.Sprintf("%s%d/10%s", output.BrightYellow, result.Complexity, output.Reset))
	kvTable.Print()

	// 依赖列表使用表格
	if len(result.Project.Dependencies) > 0 {
		fmt.Println()
		output.PrintSubHeader(fmt.Sprintf("依赖列表 (%d 个)", len(result.Project.Dependencies)))

		depTable := output.NewTable("名称", "版本")
		depTable.SetHeaderColor(output.BrightMagenta)
		count := min(10, len(result.Project.Dependencies))
		for _, dep := range result.Project.Dependencies[:count] {
			depTable.AddRow(dep.Name, dep.Version)
		}
		depTable.Print()

		if len(result.Project.Dependencies) > 10 {
			fmt.Printf("  %s... 还有 %d 个依赖%s\n", output.Dim, len(result.Project.Dependencies)-10, output.Reset)
		}
	}

	// 核心模块使用表格
	if len(result.CoreModules) > 0 {
		fmt.Println()
		output.PrintSubHeader("核心模块")

		modTable := output.NewTable("模块", "路径", "说明")
		modTable.SetHeaderColor(output.BrightCyan)
		for _, mod := range result.CoreModules {
			modTable.AddRow(mod.Name, mod.Path, mod.Description)
		}
		modTable.Print()
	}

	// 使用的技术
	if len(result.Technologies) > 0 {
		fmt.Println()
		output.PrintSubHeader("使用的技术")

		techTable := output.NewTable("技术", "类别", "说明")
		techTable.SetHeaderColor(output.BrightGreen)
		for _, tech := range result.Technologies {
			techTable.AddRow(tech.Name, tech.Category, tech.Description)
		}
		techTable.Print()
	}

	// 学习建议使用编号列表
	if len(result.Suggestions) > 0 {
		fmt.Println()
		output.PrintSubHeader("学习建议")
		fmt.Print(output.NumberedList(result.Suggestions))
	}
}

func runCrossLang(projectPath, targetLang string) {
	// 检查是否是远程 URL
	if analyzer.IsRemoteURL(projectPath) {
		fmt.Printf("检测到远程项目: %s\n", projectPath)
		fmt.Println("正在克隆...")

		remote := analyzer.NewRemoteProject("")
		localPath, err := remote.Clone(projectPath)
		if err != nil {
			fmt.Printf("克隆失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已克隆到: %s\n\n", localPath)
		projectPath = localPath
	}

	// 创建进度条
	steps := []string{
		"分析源项目",
		"识别语言特性",
		"映射库依赖",
		"分析语法差异",
		"识别潜在陷阱",
		"生成迁移建议",
	}
	progress := output.NewTaskProgress(steps)

	fmt.Printf("\n%s%s 跨语言分析: %s -> %s%s\n\n",
		output.Bold, output.BrightCyan, filepath.Base(projectPath), targetLang, output.Reset)

	progress.Start()

	// 先分析项目
	progress.UpdateWithMessage("分析源项目")
	a := analyzer.NewAnalyzer()
	result, err := a.Analyze(projectPath)
	if err != nil {
		progress.Error("分析失败: " + err.Error())
		progress.Complete()
		os.Exit(1)
	}
	progress.Done("分析源项目")

	// 跨语言分析
	progress.UpdateWithMessage("识别语言特性")
	time.Sleep(80 * time.Millisecond)
	progress.Done("识别语言特性")

	progress.UpdateWithMessage("映射库依赖")
	cla := crosslang.NewCrossLangAnalyzer()
	report, err := cla.Analyze(result.Project, analyzer.Language(targetLang))
	if err != nil {
		progress.Error("跨语言分析失败: " + err.Error())
		progress.Complete()
		os.Exit(1)
	}
	progress.Done("映射库依赖")

	progress.UpdateWithMessage("分析语法差异")
	time.Sleep(60 * time.Millisecond)
	progress.Done("分析语法差异")

	progress.UpdateWithMessage("识别潜在陷阱")
	time.Sleep(60 * time.Millisecond)
	progress.Done("识别潜在陷阱")

	progress.UpdateWithMessage("生成迁移建议")
	time.Sleep(40 * time.Millisecond)
	progress.Done("生成迁移建议")

	progress.Complete()
	fmt.Printf("\n%s✓ 跨语言分析完成%s\n\n", output.BrightGreen, output.Reset)

	// 输出结果
	fmt.Println(report.Summary)
	fmt.Println("=" + strings.Repeat("=", 50))

	if len(report.LibraryMappings) > 0 {
		fmt.Println("\n库映射建议:")
		for _, lib := range report.LibraryMappings {
			fmt.Printf("  %s -> %s (推荐)\n", lib.SourceLib, lib.Recommended)
			if lib.Notes != "" {
				fmt.Printf("    注: %s\n", lib.Notes)
			}
		}
	}

	if len(report.Pitfalls) > 0 {
		fmt.Println("\n潜在陷阱:")
		for _, p := range report.Pitfalls {
			stars := strings.Repeat("⚠", p.Severity)
			fmt.Printf("  %s %s\n", stars, p.Name)
			fmt.Printf("    %s\n", p.Description)
			fmt.Printf("    建议: %s\n", p.Advice)
		}
	}

	if len(report.Recommendations) > 0 {
		fmt.Println("\n迁移建议:")
		for _, rec := range report.Recommendations {
			fmt.Printf("  [%d] %s\n", rec.Priority, rec.Title)
			fmt.Printf("      %s\n", rec.Description)
		}
	}
}

func runExtract(projectPath string) {
	// 检查是否是远程 URL
	if analyzer.IsRemoteURL(projectPath) {
		fmt.Printf("检测到远程项目: %s\n", projectPath)
		fmt.Println("正在克隆...")

		remote := analyzer.NewRemoteProject("")
		localPath, err := remote.Clone(projectPath)
		if err != nil {
			fmt.Printf("克隆失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已克隆到: %s\n\n", localPath)
		projectPath = localPath
	}

	// 创建进度条
	steps := []string{
		"分析项目结构",
		"识别核心组件",
		"提取技术点",
		"评估学习难度",
		"规划学习路径",
	}
	progress := output.NewTaskProgress(steps)

	fmt.Printf("\n%s%s 提取核心技术: %s%s\n\n",
		output.Bold, output.BrightCyan, filepath.Base(projectPath), output.Reset)

	progress.Start()

	// 先分析项目
	progress.UpdateWithMessage("分析项目结构")
	a := analyzer.NewAnalyzer()
	result, err := a.Analyze(projectPath)
	if err != nil {
		progress.Error("分析失败: " + err.Error())
		progress.Complete()
		os.Exit(1)
	}
	progress.Done("分析项目结构")

	progress.UpdateWithMessage("识别核心组件")
	time.Sleep(80 * time.Millisecond)
	progress.Done("识别核心组件")

	// 提取技术
	progress.UpdateWithMessage("提取技术点")
	e := extractor.NewExtractor()
	extraction, err := e.Extract(result)
	if err != nil {
		progress.Error("提取失败: " + err.Error())
		progress.Complete()
		os.Exit(1)
	}
	progress.Done("提取技术点")

	progress.UpdateWithMessage("评估学习难度")
	time.Sleep(60 * time.Millisecond)
	progress.Done("评估学习难度")

	progress.UpdateWithMessage("规划学习路径")
	time.Sleep(40 * time.Millisecond)
	progress.Done("规划学习路径")

	progress.Complete()
	fmt.Printf("\n%s✓ 技术提取完成%s\n", output.BrightGreen, output.Reset)

	// 使用表格化输出
	output.PrintHeader("技术提取结果")

	// 统计信息
	kvTable := output.NewKeyValueTable()
	kvTable.Add("核心技术点", fmt.Sprintf("%s%d 个%s", output.BrightGreen, len(extraction.Technologies), output.Reset))
	kvTable.Add("预计总时间", fmt.Sprintf("%s%d 分钟%s", output.BrightYellow, extraction.TotalTime, output.Reset))
	kvTable.Print()

	// 技术列表表格
	fmt.Println()
	output.PrintSubHeader("核心技术列表")

	techTable := output.NewTable("序号", "技术名称", "难度", "时间", "类别")
	techTable.SetHeaderColor(output.BrightCyan)

	for i, tech := range extraction.Technologies {
		stars := strings.Repeat("⭐", tech.Difficulty)
		timeStr := fmt.Sprintf("%d 分钟", tech.EstimatedMin)
		techTable.AddRow(
			fmt.Sprintf("%d", i+1),
			tech.Name,
			stars,
			timeStr,
			tech.Category,
		)
	}
	techTable.Print()

	// 推荐学习顺序
	fmt.Println()
	output.PrintSubHeader("推荐学习顺序")
	fmt.Print(output.NumberedList(extraction.LearningPath))
}

func runTUI() {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".rebuild")
	tui.MustRun(dataDir)
}

func runGenerateCommand(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: rebuild generate <subcommand>")
		fmt.Println("  list                    列出所有项目模板")
		fmt.Println("  <template> <name>       生成项目")
		return
	}

	g := generator.NewGenerator()

	switch args[0] {
	case "list":
		templates := g.ListTemplates()
		output.PrintHeader(fmt.Sprintf("项目模板 (%d 个)", len(templates)))

		// 使用表格显示模板
		tmplTable := output.NewTable("名称", "ID", "说明", "需要技术")
		tmplTable.SetHeaderColor(output.BrightMagenta)

		for _, t := range templates {
			techs := strings.Join(t.RequiredTechs, ", ")
			if len(techs) > 30 {
				techs = techs[:27] + "..."
			}
			tmplTable.AddRow(t.Name, t.ID, t.Description, techs)
		}
		tmplTable.Print()

		fmt.Printf("\n  %s提示: 使用 'rebuild generate <id> <项目名>' 生成项目%s\n", output.Dim, output.Reset)

	default:
		if len(args) < 2 {
			fmt.Println("Usage: rebuild generate <template-id> <project-name>")
			return
		}

		templateID := args[0]
		projectName := args[1]

		// 确定输出目录
		outputDir := "."
		if len(args) >= 3 {
			outputDir = args[2]
		}

		config := &generator.ProjectConfig{
			Name:        projectName,
			Description: fmt.Sprintf("基于 %s 模板生成的项目", templateID),
			OutputDir:   outputDir,
			TargetLang:  "go",
		}

		result, err := g.GenerateFromTemplate(templateID, config)
		if err != nil {
			fmt.Printf("生成失败: %v\n", err)
			os.Exit(1)
		}

		if !result.Success {
			output.PrintError("项目生成失败")
			for _, e := range result.Errors {
				fmt.Printf("  %s✗%s %s\n", output.BrightRed, output.Reset, e)
			}
			os.Exit(1)
		}

		output.PrintSuccess("项目生成成功!")
		output.PrintHeader("生成结果")

		// 项目信息
		kvTable := output.NewKeyValueTable()
		kvTable.Add("项目路径", output.BrightCyan+result.Project.Path+output.Reset)
		kvTable.Add("生成文件", fmt.Sprintf("%s%d 个%s", output.BrightGreen, len(result.Project.Files), output.Reset))
		kvTable.Print()

		// 文件列表表格
		fmt.Println()
		output.PrintSubHeader("生成的文件")

		fileTable := output.NewTable("文件", "说明")
		fileTable.SetHeaderColor(output.BrightGreen)
		for _, f := range result.Project.Files {
			fileTable.AddRow(f.Path, f.Description)
		}
		fileTable.Print()

		// 警告
		if len(result.Warnings) > 0 {
			fmt.Println()
			output.PrintSubHeader("警告")
			for _, w := range result.Warnings {
				fmt.Printf("  %s⚠%s %s\n", output.BrightYellow, output.Reset, w)
			}
		}

		// 后续步骤
		fmt.Println()
		output.PrintSubHeader("后续步骤")
		fmt.Print(output.NumberedList(result.Project.NextSteps))

		// 快速开始提示
		fmt.Printf("\n  %s运行以下命令开始:%s\n", output.Dim, output.Reset)
		fmt.Printf("    %scd %s%s\n", output.BrightCyan, result.Project.Path, output.Reset)
	}
}

func runDemoCommand(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: rebuild demo <subcommand>")
		fmt.Println("  list     列出所有 Demo")
		fmt.Println("  start    开始一个 Demo")
		fmt.Println("  status   查看学习进度")
		return
	}

	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".rebuild")
	runner := demo.NewRunner(dataDir)

	switch args[0] {
	case "list":
		demos := runner.ListDemos()
		output.PrintHeader(fmt.Sprintf("Demo 列表 (%d 个)", len(demos)))

		statuses := runner.GetAllDemoStatus()

		// 使用表格显示 Demo 列表
		demoTable := output.NewTable("状态", "名称", "ID", "进度")
		demoTable.SetHeaderColor(output.BrightCyan)

		for _, status := range statuses {
			var marker string
			if status.Completed {
				marker = output.BrightGreen + "✓ 完成" + output.Reset
			} else if status.Progress > 0 {
				marker = output.BrightYellow + "○ 进行中" + output.Reset
			} else {
				marker = output.Dim + "○ 未开始" + output.Reset
			}

			progress := fmt.Sprintf("%d/%d", status.Current, status.Steps)
			demoTable.AddRow(marker, status.Title, status.ID, progress)
		}
		demoTable.Print()

		fmt.Printf("\n  %s提示: 使用 'rebuild demo start <id>' 开始学习%s\n", output.Dim, output.Reset)

	case "start":
		if len(args) < 2 {
			apperrors.QuickError("缺少 Demo ID 参数",
				"使用 'rebuild demo list' 查看可用的 Demo",
				"示例: rebuild demo start linux-namespace")
			return
		}
		demoID := args[1]
		d, err := runner.StartDemo(demoID)
		if err != nil {
			apperrors.HandleDemoError(demoID, err).Print()
			return
		}

		fmt.Printf("🎯 %s\n", d.Title)
		fmt.Printf("目标: %s\n", d.Goal)
		fmt.Printf("预计时间: %d 分钟\n\n", d.EstimatedMin)

		step, _ := runner.GetCurrentStep()
		if step != nil {
			fmt.Printf("📝 Step %d: %s\n\n", step.Order, step.Title)
			fmt.Println(step.Explanation)
			fmt.Println("\n代码:")
			fmt.Println("```")
			fmt.Println(step.Code)
			fmt.Println("```")
			if step.RunCommand != "" {
				fmt.Printf("\n运行: %s\n", step.RunCommand)
			}
			if step.Expected != "" {
				fmt.Printf("预期: %s\n", step.Expected)
			}
		}

	case "status":
		userProgress := runner.GetProgress()
		output.PrintHeader("学习进度")

		// 统计信息使用键值对表格
		kvTable := output.NewKeyValueTable()
		kvTable.Add("已完成 Demo", fmt.Sprintf("%s%d 个%s", output.BrightGreen, len(userProgress.CompletedDemos), output.Reset))
		kvTable.Add("已解锁技术", fmt.Sprintf("%s%d 个%s", output.BrightCyan, len(userProgress.UnlockedTechs), output.Reset))
		kvTable.Add("总学习时间", fmt.Sprintf("%s%d 分钟%s", output.BrightYellow, userProgress.TotalTime, output.Reset))
		kvTable.Print()

		if userProgress.CurrentDemo != "" {
			fmt.Printf("\n  %s当前进行中:%s %s (步骤 %d)\n",
				output.BrightYellow, output.Reset,
				userProgress.CurrentDemo, userProgress.CurrentStep+1)
		}

		if len(userProgress.CompletedDemos) > 0 {
			fmt.Println()
			output.PrintSubHeader("已完成的 Demo")
			completedTable := output.NewCompactTable("序号", "Demo ID")
			for i, id := range userProgress.CompletedDemos {
				completedTable.AddRow(fmt.Sprintf("%d", i+1), output.BrightGreen+"✓ "+id+output.Reset)
			}
			completedTable.Print()
		}

		if len(userProgress.UnlockedTechs) > 0 {
			fmt.Println()
			output.PrintSubHeader("已解锁技术")
			techTable := output.NewCompactTable("序号", "技术")
			for i, tech := range userProgress.UnlockedTechs {
				techTable.AddRow(fmt.Sprintf("%d", i+1), output.BrightCyan+"🔓 "+tech+output.Reset)
			}
			techTable.Print()
		}

	case "show":
		if len(args) < 2 {
			fmt.Println("Usage: rebuild demo show <demo-id>")
			return
		}
		d := runner.GetDemo(args[1])
		if d == nil {
			fmt.Printf("Demo 不存在: %s\n", args[1])
			return
		}

		// 输出完整 Demo 信息 (JSON)
		data, _ := json.MarshalIndent(d, "", "  ")
		fmt.Println(string(data))

	default:
		fmt.Printf("未知子命令: %s\n", args[0])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func runAchievementCommand(args []string) {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".rebuild")
	manager := achievement.NewManager(dataDir)

	subcommand := ""
	if len(args) > 0 {
		subcommand = args[0]
	}

	switch subcommand {
	case "list", "":
		// 默认显示所有成就
		manager.PrintAllAchievements()

	case "stats":
		// 显示统计信息
		manager.PrintStats()

	case "summary":
		// 显示摘要
		manager.PrintSummary()

	default:
		fmt.Println("Usage: rebuild achievement [subcommand]")
		fmt.Println()
		fmt.Println("Subcommands:")
		fmt.Println("  list     显示所有成就 (默认)")
		fmt.Println("  stats    显示学习统计")
		fmt.Println("  summary  显示成就摘要")
	}
}
