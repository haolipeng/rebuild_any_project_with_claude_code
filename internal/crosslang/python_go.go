package crosslang

import "github.com/rebuild-any-project/rebuild/internal/analyzer"

// PythonToGoMapping Python 到 Go 的映射规则
var PythonToGoMapping = LanguageMapping{
	SourceLang: analyzer.LangPython,
	TargetLang: analyzer.LangGo,
	Libraries:  pythonGoLibraries,
	Patterns:   pythonGoPatterns,
	Idioms:     pythonGoIdioms,
}

var pythonGoLibraries = []LibraryMapping{
	// Web 框架
	{
		SourceLib:   "flask",
		SourceUsage: "Web 框架",
		TargetLibs:  []string{"net/http", "gin-gonic/gin", "labstack/echo", "gofiber/fiber"},
		Recommended: "gin-gonic/gin",
		Notes:       "Gin 与 Flask 风格相似，都支持中间件和路由组",
		Example: CodeExample{
			Source: `from flask import Flask
app = Flask(__name__)

@app.route('/')
def hello():
    return 'Hello World!'`,
			Target: `package main

import "github.com/gin-gonic/gin"

func main() {
    r := gin.Default()
    r.GET("/", func(c *gin.Context) {
        c.String(200, "Hello World!")
    })
    r.Run()
}`,
			Description: "Flask 的装饰器路由 vs Gin 的显式路由注册",
		},
	},
	{
		SourceLib:   "django",
		SourceUsage: "全栈 Web 框架",
		TargetLibs:  []string{"beego/beego", "gobuffalo/buffalo"},
		Recommended: "beego/beego",
		Notes:       "Beego 提供类似 Django 的 MVC 结构",
	},
	{
		SourceLib:   "fastapi",
		SourceUsage: "异步 API 框架",
		TargetLibs:  []string{"gin-gonic/gin", "gofiber/fiber"},
		Recommended: "gofiber/fiber",
		Notes:       "Fiber 基于 fasthttp，性能优秀",
	},
	// 模板引擎
	{
		SourceLib:   "jinja2",
		SourceUsage: "模板引擎",
		TargetLibs:  []string{"html/template", "flosch/pongo2"},
		Recommended: "html/template",
		Notes:       "Go 标准库模板语法与 Jinja2 不同，pongo2 更接近 Jinja2",
	},
	// CLI 框架
	{
		SourceLib:   "click",
		SourceUsage: "CLI 框架",
		TargetLibs:  []string{"spf13/cobra", "urfave/cli"},
		Recommended: "spf13/cobra",
		Notes:       "Cobra 是 Go 中最流行的 CLI 框架",
	},
	// HTTP 客户端
	{
		SourceLib:   "requests",
		SourceUsage: "HTTP 客户端",
		TargetLibs:  []string{"net/http", "go-resty/resty"},
		Recommended: "go-resty/resty",
		Notes:       "resty 的 API 更接近 requests 的风格",
	},
	// 数据库
	{
		SourceLib:   "sqlalchemy",
		SourceUsage: "ORM",
		TargetLibs:  []string{"gorm.io/gorm", "ent/ent", "sqlx"},
		Recommended: "gorm.io/gorm",
		Notes:       "GORM 是 Go 中最流行的 ORM",
	},
	// 异步
	{
		SourceLib:   "asyncio",
		SourceUsage: "异步编程",
		TargetLibs:  []string{"goroutine + channel"},
		Recommended: "goroutine + channel",
		Notes:       "Go 的并发模型与 Python asyncio 完全不同，使用 goroutine 和 channel",
	},
}

var pythonGoPatterns = []PatternMapping{
	{
		Name:        "装饰器模式",
		SourceImpl:  "Python 装饰器 @decorator",
		TargetImpl:  "Go 高阶函数或中间件",
		Explanation: "Go 没有装饰器语法，使用函数包装或中间件模式",
	},
	{
		Name:        "类继承",
		SourceImpl:  "Python class 继承",
		TargetImpl:  "Go 组合 + 接口",
		Explanation: "Go 不支持类继承，使用组合和接口实现多态",
	},
	{
		Name:        "异常处理",
		SourceImpl:  "Python try/except",
		TargetImpl:  "Go error 返回值",
		Explanation: "Go 使用显式错误返回而非异常",
	},
	{
		Name:        "上下文管理器",
		SourceImpl:  "Python with 语句",
		TargetImpl:  "Go defer",
		Explanation: "Go 使用 defer 延迟执行清理操作",
	},
}

var pythonGoIdioms = []IdiomMapping{
	{
		Category:    "error_handling",
		SourceIdiom: "raise Exception / try-except",
		TargetIdiom: "return error / if err != nil",
		Pitfalls:    "Go 中必须显式检查每个错误，不能忽略",
	},
	{
		Category:    "null_handling",
		SourceIdiom: "None / if x is None",
		TargetIdiom: "nil / if x == nil (指针) 或零值",
		Pitfalls:    "Go 中非指针类型有零值，不是 nil",
	},
	{
		Category:    "collections",
		SourceIdiom: "list / dict / set",
		TargetIdiom: "slice / map / map[T]struct{}",
		Pitfalls:    "Go 没有内置 set，用 map[T]struct{} 模拟",
	},
	{
		Category:    "string_formatting",
		SourceIdiom: "f-string / format()",
		TargetIdiom: "fmt.Sprintf",
		Pitfalls:    "Go 没有字符串插值语法",
	},
	{
		Category:    "type_system",
		SourceIdiom: "动态类型 / duck typing",
		TargetIdiom: "静态类型 / interface",
		Pitfalls:    "Go 需要显式定义类型，但 interface{} 可以接收任意类型",
	},
}
