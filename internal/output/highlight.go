package output

import (
	"bytes"
	"io"
	"os"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// Highlighter 代码高亮器
type Highlighter struct {
	style     *chroma.Style
	formatter chroma.Formatter
}

// NewHighlighter 创建高亮器
func NewHighlighter() *Highlighter {
	// 使用 monokai 风格，适合深色终端
	style := styles.Get("monokai")
	if style == nil {
		style = styles.Fallback
	}

	// 使用终端 256 色格式
	formatter := formatters.Get("terminal256")
	if formatter == nil {
		formatter = formatters.Fallback
	}

	return &Highlighter{
		style:     style,
		formatter: formatter,
	}
}

// Highlight 高亮代码
func (h *Highlighter) Highlight(code, language string) string {
	// 获取词法分析器
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Analyse(code)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	// 执行词法分析
	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		return code
	}

	// 格式化输出
	var buf bytes.Buffer
	err = h.formatter.Format(&buf, h.style, iterator)
	if err != nil {
		return code
	}

	return buf.String()
}

// HighlightToWriter 高亮代码并写入 writer
func (h *Highlighter) HighlightToWriter(w io.Writer, code, language string) error {
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Analyse(code)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		_, err = w.Write([]byte(code))
		return err
	}

	return h.formatter.Format(w, h.style, iterator)
}

// Print 直接打印高亮代码
func (h *Highlighter) Print(code, language string) {
	h.HighlightToWriter(os.Stdout, code, language)
}

// DetectLanguage 根据代码内容检测语言
func DetectLanguage(code string) string {
	// 简单的语言检测
	if strings.Contains(code, "package main") || strings.Contains(code, "func ") {
		return "go"
	}
	if strings.Contains(code, "def ") || strings.Contains(code, "import ") {
		return "python"
	}
	if strings.Contains(code, "const ") || strings.Contains(code, "function ") {
		return "javascript"
	}
	if strings.Contains(code, "#!/bin/bash") || strings.Contains(code, "#!/bin/sh") {
		return "bash"
	}
	return "text"
}

// HighlightAuto 自动检测语言并高亮
func (h *Highlighter) HighlightAuto(code string) string {
	lang := DetectLanguage(code)
	return h.Highlight(code, lang)
}

// 默认高亮器实例
var defaultHighlighter = NewHighlighter()

// Highlight 使用默认高亮器
func Highlight(code, language string) string {
	return defaultHighlighter.Highlight(code, language)
}

// HighlightAuto 使用默认高亮器自动检测
func HighlightAuto(code string) string {
	return defaultHighlighter.HighlightAuto(code)
}

// PrintCode 打印高亮代码
func PrintCode(code, language string) {
	defaultHighlighter.Print(code, language)
}
