package analyzer

import (
	"os"
	"path/filepath"
	"strings"
)

// Detector 项目类型和语言检测器
type Detector struct{}

// NewDetector 创建检测器
func NewDetector() *Detector {
	return &Detector{}
}

// DetectLanguage 检测项目主要语言
func (d *Detector) DetectLanguage(projectPath string) Language {
	indicators := map[Language][]string{
		LangGo:         {"go.mod", "go.sum", "*.go"},
		LangPython:     {"requirements.txt", "setup.py", "pyproject.toml", "*.py"},
		LangJavaScript: {"package.json", "*.js"},
		LangTypeScript: {"tsconfig.json", "*.ts"},
		LangJava:       {"pom.xml", "build.gradle", "*.java"},
		LangC:          {"Makefile", "CMakeLists.txt", "*.c", "*.h"},
		LangCpp:        {"CMakeLists.txt", "*.cpp", "*.cc", "*.hpp"},
		LangRust:       {"Cargo.toml", "*.rs"},
	}

	scores := make(map[Language]int)

	for lang, patterns := range indicators {
		for _, pattern := range patterns {
			if strings.Contains(pattern, "*") {
				// 通配符模式，搜索文件
				matches, _ := filepath.Glob(filepath.Join(projectPath, pattern))
				if len(matches) > 0 {
					scores[lang] += len(matches)
				}
				// 也检查子目录
				filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return nil
					}
					if !info.IsDir() {
						matched, _ := filepath.Match(pattern, info.Name())
						if matched {
							scores[lang]++
						}
					}
					return nil
				})
			} else {
				// 精确文件名
				if _, err := os.Stat(filepath.Join(projectPath, pattern)); err == nil {
					scores[lang] += 10 // 配置文件权重更高
				}
			}
		}
	}

	// 找出得分最高的语言
	var maxLang Language = LangUnknown
	maxScore := 0
	for lang, score := range scores {
		if score > maxScore {
			maxScore = score
			maxLang = lang
		}
	}

	return maxLang
}

// DetectProjectType 检测项目类型
func (d *Detector) DetectProjectType(projectPath string, lang Language) ProjectType {
	// 基于文件和目录结构检测项目类型
	typeIndicators := map[ProjectType][]string{
		ProjectTypeWeb: {
			"routes", "handlers", "controllers", "views", "templates",
			"static", "public", "api", "server", "http",
		},
		ProjectTypeCLI: {
			"cmd", "cli", "commands", "main.go", "main.py", "__main__.py",
		},
		ProjectTypeLibrary: {
			"pkg", "lib", "src", "include",
		},
		ProjectTypeContainer: {
			"Dockerfile", "docker-compose.yml", "container", "runtime",
			"namespace", "cgroup",
		},
		ProjectTypeDatabase: {
			"db", "database", "storage", "engine", "index", "btree", "lsm",
		},
		ProjectTypeNetwork: {
			"net", "network", "protocol", "tcp", "udp", "socket", "conn",
		},
	}

	scores := make(map[ProjectType]int)

	entries, err := os.ReadDir(projectPath)
	if err != nil {
		return ProjectTypeUnknown
	}

	for _, entry := range entries {
		name := strings.ToLower(entry.Name())
		for ptype, indicators := range typeIndicators {
			for _, indicator := range indicators {
				if strings.Contains(name, strings.ToLower(indicator)) {
					scores[ptype]++
				}
			}
		}
	}

	// 也检查子目录
	filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		relPath, _ := filepath.Rel(projectPath, path)
		name := strings.ToLower(relPath)

		for ptype, indicators := range typeIndicators {
			for _, indicator := range indicators {
				if strings.Contains(name, strings.ToLower(indicator)) {
					scores[ptype]++
				}
			}
		}
		return nil
	})

	// 找出得分最高的类型
	var maxType ProjectType = ProjectTypeUnknown
	maxScore := 0
	for ptype, score := range scores {
		if score > maxScore {
			maxScore = score
			maxType = ptype
		}
	}

	return maxType
}

// DetectDependencies 检测项目依赖
func (d *Detector) DetectDependencies(projectPath string, lang Language) []Dependency {
	var deps []Dependency

	switch lang {
	case LangGo:
		deps = d.detectGoDeps(projectPath)
	case LangPython:
		deps = d.detectPythonDeps(projectPath)
	case LangJavaScript, LangTypeScript:
		deps = d.detectNodeDeps(projectPath)
	case LangJava:
		deps = d.detectJavaDeps(projectPath)
	}

	return deps
}

func (d *Detector) detectGoDeps(projectPath string) []Dependency {
	var deps []Dependency

	goModPath := filepath.Join(projectPath, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		return deps
	}

	lines := strings.Split(string(content), "\n")
	inRequire := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "require (") {
			inRequire = true
			continue
		}
		if line == ")" {
			inRequire = false
			continue
		}

		if inRequire || strings.HasPrefix(line, "require ") {
			line = strings.TrimPrefix(line, "require ")
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				deps = append(deps, Dependency{
					Name:    parts[0],
					Version: parts[1],
				})
			}
		}
	}

	return deps
}

func (d *Detector) detectPythonDeps(projectPath string) []Dependency {
	var deps []Dependency

	reqPath := filepath.Join(projectPath, "requirements.txt")
	content, err := os.ReadFile(reqPath)
	if err != nil {
		return deps
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 解析 package==version 或 package>=version 等格式
		var name, version string
		for _, sep := range []string{"==", ">=", "<=", "~=", "!="} {
			if idx := strings.Index(line, sep); idx != -1 {
				name = line[:idx]
				version = line[idx+len(sep):]
				break
			}
		}
		if name == "" {
			name = line
		}

		deps = append(deps, Dependency{
			Name:    name,
			Version: version,
		})
	}

	return deps
}

func (d *Detector) detectNodeDeps(projectPath string) []Dependency {
	var deps []Dependency

	// 简化实现，实际应该解析 package.json
	pkgPath := filepath.Join(projectPath, "package.json")
	if _, err := os.Stat(pkgPath); err == nil {
		// TODO: 解析 package.json
	}

	return deps
}

func (d *Detector) detectJavaDeps(projectPath string) []Dependency {
	var deps []Dependency

	// 简化实现，实际应该解析 pom.xml 或 build.gradle
	pomPath := filepath.Join(projectPath, "pom.xml")
	if _, err := os.Stat(pomPath); err == nil {
		// TODO: 解析 pom.xml
	}

	return deps
}
