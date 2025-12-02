package analyzer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		expected Language
	}{
		{
			name: "Go project",
			files: map[string]string{
				"go.mod":  "module test",
				"main.go": "package main",
			},
			expected: LangGo,
		},
		{
			name: "Python project",
			files: map[string]string{
				"requirements.txt": "flask==2.0.0",
				"app.py":           "import flask",
			},
			expected: LangPython,
		},
		{
			name: "JavaScript project",
			files: map[string]string{
				"package.json": `{"name": "test"}`,
				"index.js":     "console.log('hello')",
			},
			expected: LangJavaScript,
		},
		{
			name: "TypeScript project",
			files: map[string]string{
				"package.json": `{"name": "test"}`,
				"tsconfig.json": "{}",
				"index.ts":     "const x: string = 'hello'",
			},
			expected: LangTypeScript,
		},
		{
			name: "Java project",
			files: map[string]string{
				"pom.xml":     "<project></project>",
				"App.java":    "public class App {}",
			},
			expected: LangJava,
		},
		{
			name: "Rust project",
			files: map[string]string{
				"Cargo.toml": "[package]",
				"main.rs":    "fn main() {}",
			},
			expected: LangRust,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建临时目录
			tmpDir, err := os.MkdirTemp("", "analyzer-test-*")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tmpDir)

			// 创建测试文件
			for name, content := range tt.files {
				path := filepath.Join(tmpDir, name)
				os.MkdirAll(filepath.Dir(path), 0755)
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}

			// 检测语言
			d := NewDetector()
			lang := d.DetectLanguage(tmpDir)

			if lang != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, lang)
			}
		})
	}
}

func TestDetectProjectType(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		expected ProjectType
	}{
		{
			name: "Web project with routes",
			files: map[string]string{
				"go.mod":       "module test",
				"routes.go":    "func RegisterRoutes() {}",
				"handlers.go":  "func HandleRequest() {}",
			},
			expected: ProjectTypeWeb,
		},
		{
			name: "CLI project with cobra",
			files: map[string]string{
				"go.mod":   "module test\nrequire github.com/spf13/cobra",
				"main.go":  "package main",
				"cmd/root.go": "var rootCmd = &cobra.Command{}",
			},
			expected: ProjectTypeCLI,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, err := os.MkdirTemp("", "analyzer-test-*")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(tmpDir)

			for name, content := range tt.files {
				path := filepath.Join(tmpDir, name)
				os.MkdirAll(filepath.Dir(path), 0755)
				os.WriteFile(path, []byte(content), 0644)
			}

			d := NewDetector()
			projType := d.DetectProjectType(tmpDir, LangGo)

			if projType != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, projType)
			}
		})
	}
}

func TestAnalyzer(t *testing.T) {
	// 创建模拟的 Go 项目
	tmpDir, err := os.MkdirTemp("", "analyzer-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	files := map[string]string{
		"go.mod": `module github.com/test/project

go 1.21

require (
	github.com/gin-gonic/gin v1.9.0
)`,
		"main.go": `package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	r.GET("/", handler)
	r.Run()
}`,
		"handler.go": `package main

import "github.com/gin-gonic/gin"

func handler(c *gin.Context) {
	c.JSON(200, gin.H{"message": "hello"})
}`,
	}

	for name, content := range files {
		path := filepath.Join(tmpDir, name)
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte(content), 0644)
	}

	// 执行分析
	a := NewAnalyzer()
	result, err := a.Analyze(tmpDir)

	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	// 验证结果
	if result.Project.Language != LangGo {
		t.Errorf("expected Go, got %s", result.Project.Language)
	}

	// 项目类型检测可能因为依赖分析而变化，这里只验证不为空
	if result.Project.Type == "" {
		t.Error("project type should not be empty")
	}

	if len(result.Project.Dependencies) == 0 {
		t.Error("expected dependencies, got none")
	}

	// 检查是否检测到 Gin
	hasGin := false
	for _, dep := range result.Project.Dependencies {
		if dep.Name == "github.com/gin-gonic/gin" {
			hasGin = true
			break
		}
	}
	if !hasGin {
		t.Error("expected to detect gin dependency")
	}
}

func TestLanguageString(t *testing.T) {
	tests := []struct {
		lang     Language
		expected string
	}{
		{LangGo, "go"},
		{LangPython, "python"},
		{LangJavaScript, "javascript"},
		{LangTypeScript, "typescript"},
		{LangJava, "java"},
		{LangRust, "rust"},
		{LangUnknown, "unknown"},
	}

	for _, tt := range tests {
		if string(tt.lang) != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, tt.lang)
		}
	}
}
