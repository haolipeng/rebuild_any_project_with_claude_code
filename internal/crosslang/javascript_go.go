package crosslang

import "github.com/rebuild-any-project/rebuild/internal/analyzer"

// JavaScriptToGoMapping JavaScript 到 Go 的映射规则
var JavaScriptToGoMapping = LanguageMapping{
	SourceLang: analyzer.LangJavaScript,
	TargetLang: analyzer.LangGo,
	Libraries:  jsGoLibraries,
	Patterns:   jsGoPatterns,
	Idioms:     jsGoIdioms,
}

// TypeScriptToGoMapping TypeScript 到 Go 的映射规则
var TypeScriptToGoMapping = LanguageMapping{
	SourceLang: analyzer.LangTypeScript,
	TargetLang: analyzer.LangGo,
	Libraries:  jsGoLibraries,
	Patterns:   jsGoPatterns,
	Idioms:     tsGoIdioms,
}

var jsGoLibraries = []LibraryMapping{
	// Web 框架
	{
		SourceLib:   "express",
		SourceUsage: "Web 框架",
		TargetLibs:  []string{"net/http", "gin-gonic/gin", "gofiber/fiber", "labstack/echo"},
		Recommended: "gin-gonic/gin",
		Notes:       "Express 的中间件模式与 Gin 类似",
		Example: CodeExample{
			Source: `const express = require('express')
const app = express()

app.get('/', (req, res) => {
    res.send('Hello World!')
})

app.listen(3000)`,
			Target: `package main

import "github.com/gin-gonic/gin"

func main() {
    r := gin.Default()
    r.GET("/", func(c *gin.Context) {
        c.String(200, "Hello World!")
    })
    r.Run(":3000")
}`,
			Description: "Express 路由 vs Gin 路由",
		},
	},
	{
		SourceLib:   "koa",
		SourceUsage: "轻量 Web 框架",
		TargetLibs:  []string{"net/http", "labstack/echo"},
		Recommended: "labstack/echo",
		Notes:       "Koa 的洋葱模型与 Echo 的中间件模式相似",
	},
	{
		SourceLib:   "fastify",
		SourceUsage: "高性能 Web 框架",
		TargetLibs:  []string{"gofiber/fiber", "valyala/fasthttp"},
		Recommended: "gofiber/fiber",
		Notes:       "Fiber 基于 fasthttp，性能导向与 Fastify 类似",
	},
	{
		SourceLib:   "nestjs",
		SourceUsage: "企业级框架",
		TargetLibs:  []string{"go-kratos/kratos", "go-micro/micro"},
		Recommended: "go-kratos/kratos",
		Notes:       "Kratos 提供类似 NestJS 的企业级架构",
	},
	// HTTP 客户端
	{
		SourceLib:   "axios",
		SourceUsage: "HTTP 客户端",
		TargetLibs:  []string{"net/http", "go-resty/resty"},
		Recommended: "go-resty/resty",
		Notes:       "resty 的链式 API 风格与 axios 类似",
	},
	{
		SourceLib:   "node-fetch",
		SourceUsage: "Fetch API",
		TargetLibs:  []string{"net/http"},
		Recommended: "net/http",
		Notes:       "Go 标准库 http 包功能足够强大",
	},
	// 数据库
	{
		SourceLib:   "sequelize",
		SourceUsage: "ORM",
		TargetLibs:  []string{"gorm.io/gorm", "ent/ent"},
		Recommended: "gorm.io/gorm",
		Notes:       "GORM 是 Go 中最流行的 ORM",
	},
	{
		SourceLib:   "typeorm",
		SourceUsage: "TypeScript ORM",
		TargetLibs:  []string{"gorm.io/gorm", "ent/ent"},
		Recommended: "ent/ent",
		Notes:       "Ent 的类型安全特性与 TypeORM 类似",
	},
	{
		SourceLib:   "mongoose",
		SourceUsage: "MongoDB ODM",
		TargetLibs:  []string{"go.mongodb.org/mongo-driver"},
		Recommended: "go.mongodb.org/mongo-driver",
		Notes:       "官方 MongoDB Go 驱动",
	},
	{
		SourceLib:   "prisma",
		SourceUsage: "现代 ORM",
		TargetLibs:  []string{"ent/ent", "sqlc"},
		Recommended: "ent/ent",
		Notes:       "Ent 提供类似 Prisma 的代码生成和类型安全",
	},
	// CLI
	{
		SourceLib:   "commander",
		SourceUsage: "CLI 框架",
		TargetLibs:  []string{"spf13/cobra", "urfave/cli"},
		Recommended: "spf13/cobra",
		Notes:       "Cobra 功能比 commander 更丰富",
	},
	{
		SourceLib:   "yargs",
		SourceUsage: "参数解析",
		TargetLibs:  []string{"spf13/pflag", "jessevdk/go-flags"},
		Recommended: "spf13/pflag",
		Notes:       "pflag 是 flag 包的增强版",
	},
	// 测试
	{
		SourceLib:   "jest",
		SourceUsage: "测试框架",
		TargetLibs:  []string{"testing", "stretchr/testify"},
		Recommended: "stretchr/testify",
		Notes:       "testify 提供断言和 mock 功能",
	},
	{
		SourceLib:   "mocha",
		SourceUsage: "测试框架",
		TargetLibs:  []string{"testing", "onsi/ginkgo"},
		Recommended: "testing",
		Notes:       "Go 标准库测试已经足够",
	},
	// 工具库
	{
		SourceLib:   "lodash",
		SourceUsage: "工具函数",
		TargetLibs:  []string{"samber/lo", "thoas/go-funk"},
		Recommended: "samber/lo",
		Notes:       "lo 使用泛型实现类似 lodash 的功能",
	},
	{
		SourceLib:   "moment",
		SourceUsage: "日期处理",
		TargetLibs:  []string{"time", "jinzhu/now"},
		Recommended: "time",
		Notes:       "Go 标准库 time 包功能完备",
	},
	{
		SourceLib:   "dayjs",
		SourceUsage: "轻量日期库",
		TargetLibs:  []string{"time"},
		Recommended: "time",
		Notes:       "Go time 包足够使用",
	},
	// 验证
	{
		SourceLib:   "joi",
		SourceUsage: "数据验证",
		TargetLibs:  []string{"go-playground/validator"},
		Recommended: "go-playground/validator",
		Notes:       "validator 使用 struct tag 进行验证",
	},
	{
		SourceLib:   "zod",
		SourceUsage: "Schema 验证",
		TargetLibs:  []string{"go-playground/validator"},
		Recommended: "go-playground/validator",
		Notes:       "Go 没有完全对应的库，validator 是最接近的",
	},
	// WebSocket
	{
		SourceLib:   "socket.io",
		SourceUsage: "实时通信",
		TargetLibs:  []string{"gorilla/websocket", "olahol/melody"},
		Recommended: "gorilla/websocket",
		Notes:       "gorilla/websocket 是最流行的 WebSocket 库",
	},
	// 日志
	{
		SourceLib:   "winston",
		SourceUsage: "日志库",
		TargetLibs:  []string{"uber-go/zap", "sirupsen/logrus", "rs/zerolog"},
		Recommended: "uber-go/zap",
		Notes:       "zap 是高性能结构化日志库",
	},
	{
		SourceLib:   "pino",
		SourceUsage: "高性能日志",
		TargetLibs:  []string{"rs/zerolog", "uber-go/zap"},
		Recommended: "rs/zerolog",
		Notes:       "zerolog 与 pino 类似，追求极致性能",
	},
}

var jsGoPatterns = []PatternMapping{
	{
		Name:        "回调函数",
		SourceImpl:  "JavaScript callback(err, result)",
		TargetImpl:  "Go (result, error) 返回值",
		Explanation: "Go 使用多返回值替代回调的错误处理",
	},
	{
		Name:        "Promise/Async-Await",
		SourceImpl:  "JavaScript Promise / async-await",
		TargetImpl:  "Go goroutine + channel",
		Explanation: "Go 使用 goroutine 和 channel 实现并发，不是 Promise",
	},
	{
		Name:        "原型继承",
		SourceImpl:  "JavaScript prototype / class extends",
		TargetImpl:  "Go 组合 + 接口",
		Explanation: "Go 没有类继承，使用组合和接口实现多态",
	},
	{
		Name:        "模块系统",
		SourceImpl:  "JavaScript import/export, require",
		TargetImpl:  "Go package import",
		Explanation: "Go 的包系统基于目录，导出靠首字母大写",
	},
	{
		Name:        "中间件模式",
		SourceImpl:  "Express app.use(middleware)",
		TargetImpl:  "Go 中间件函数包装",
		Explanation: "概念类似，但 Go 使用函数包装而非方法链",
	},
}

var jsGoIdioms = []IdiomMapping{
	{
		Category:    "error_handling",
		SourceIdiom: "try-catch / Promise.catch / .then().catch()",
		TargetIdiom: "if err != nil { return err }",
		Pitfalls:    "Go 没有异常机制，必须显式检查每个错误",
	},
	{
		Category:    "async",
		SourceIdiom: "async/await, Promise.all",
		TargetIdiom: "goroutine, sync.WaitGroup, channel",
		Pitfalls:    "Go 的并发模型完全不同，需要理解 goroutine 和 channel",
	},
	{
		Category:    "null_handling",
		SourceIdiom: "null / undefined / optional chaining (?.) ",
		TargetIdiom: "nil (仅指针类型), 零值",
		Pitfalls:    "Go 非指针类型有零值，不是 nil；没有 optional chaining",
	},
	{
		Category:    "collections",
		SourceIdiom: "Array methods (map, filter, reduce)",
		TargetIdiom: "for 循环, 或使用泛型库如 samber/lo",
		Pitfalls:    "Go 没有内置的函数式集合操作，需要手写循环或使用第三方库",
	},
	{
		Category:    "string",
		SourceIdiom: "模板字符串 `${var}`",
		TargetIdiom: "fmt.Sprintf(\"%s\", var)",
		Pitfalls:    "Go 没有字符串插值，使用 fmt.Sprintf",
	},
	{
		Category:    "object",
		SourceIdiom: "对象字面量 { key: value }",
		TargetIdiom: "struct{} 或 map[string]interface{}",
		Pitfalls:    "Go 需要预定义 struct 类型，或使用 map",
	},
	{
		Category:    "spread",
		SourceIdiom: "展开运算符 ...array",
		TargetIdiom: "slice... 或 append()",
		Pitfalls:    "Go 的 ... 只能用于函数参数和 slice 追加",
	},
	{
		Category:    "destructuring",
		SourceIdiom: "解构赋值 const { a, b } = obj",
		TargetIdiom: "逐个赋值 a := obj.A",
		Pitfalls:    "Go 没有解构语法，需要逐个访问字段",
	},
}

// TypeScript 特有的惯用法
var tsGoIdioms = append(jsGoIdioms, []IdiomMapping{
	{
		Category:    "type_system",
		SourceIdiom: "TypeScript interface/type",
		TargetIdiom: "Go interface/struct",
		Pitfalls:    "Go interface 是隐式实现，TS interface 是显式的",
	},
	{
		Category:    "generics",
		SourceIdiom: "TypeScript 泛型 <T>",
		TargetIdiom: "Go 泛型 [T any]",
		Pitfalls:    "Go 1.18+ 支持泛型，语法略有不同",
	},
	{
		Category:    "enum",
		SourceIdiom: "TypeScript enum",
		TargetIdiom: "Go const + iota",
		Pitfalls:    "Go 没有 enum 关键字，用 const 和 iota 模拟",
	},
	{
		Category:    "union_types",
		SourceIdiom: "TypeScript union type (A | B)",
		TargetIdiom: "Go interface{} 或泛型约束",
		Pitfalls:    "Go 没有联合类型，需要用 interface 或泛型处理",
	},
}...)
