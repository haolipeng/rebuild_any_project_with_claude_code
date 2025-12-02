package version

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/rebuild-any-project/rebuild/internal/output"
)

// 版本信息，通过 ldflags 注入
var (
	Version   = "0.1.0"
	GitCommit = "unknown"
	BuildDate = "unknown"
	GoVersion = runtime.Version()
	Platform  = fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
)

// Info 版本信息结构
type Info struct {
	Version   string `json:"version"`
	GitCommit string `json:"git_commit"`
	BuildDate string `json:"build_date"`
	GoVersion string `json:"go_version"`
	Platform  string `json:"platform"`
}

// GetInfo 获取版本信息
func GetInfo() Info {
	return Info{
		Version:   Version,
		GitCommit: GitCommit,
		BuildDate: BuildDate,
		GoVersion: GoVersion,
		Platform:  Platform,
	}
}

// Print 打印版本信息
func Print() {
	info := GetInfo()

	// Logo
	logo := `
    ____       __          _ __    __
   / __ \___  / /_  __  __(_) /___/ /
  / /_/ / _ \/ __ \/ / / / / / __  /
 / _, _/  __/ /_/ / /_/ / / / /_/ /
/_/ |_|\___/_.___/\__,_/_/_/\__,_/
`
	fmt.Print(output.BrightCyan + logo + output.Reset)
	fmt.Println()

	// 版本信息表格
	kvTable := output.NewKeyValueTable()
	kvTable.Add("版本", output.BrightGreen+info.Version+output.Reset)
	kvTable.Add("Git Commit", info.GitCommit)
	kvTable.Add("构建日期", info.BuildDate)
	kvTable.Add("Go 版本", info.GoVersion)
	kvTable.Add("平台", info.Platform)
	kvTable.Print()

	fmt.Println()
	fmt.Printf("  %s从零学习开源项目 - https://github.com/rebuild-any-project%s\n",
		output.Dim, output.Reset)
}

// PrintShort 打印简短版本
func PrintShort() {
	fmt.Printf("rebuild version %s%s%s (%s)\n",
		output.BrightGreen, Version, output.Reset, Platform)
}

// CheckUpdate 检查更新（预留接口）
func CheckUpdate() (hasUpdate bool, latestVersion string) {
	// TODO: 实现版本检查
	return false, Version
}

// PrintBanner 打印启动横幅
func PrintBanner() {
	fmt.Printf("%s%sRebuild%s v%s - 从零学习开源项目\n",
		output.Bold, output.BrightCyan, output.Reset, Version)
	fmt.Println(strings.Repeat("─", 40))
}
