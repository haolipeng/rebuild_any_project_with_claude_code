package demo

// Web 框架相关 Demo 定义

// ContextObjectDemo Context 对象 Demo
var ContextObjectDemo = Demo{
	ID:            "context-object",
	Title:         "Context 对象: 请求上下文封装",
	Goal:          "理解 Web 框架中 Context 的设计，实现一个功能完整的 Context",
	EstimatedMin:  20,
	TechID:        "context-object",
	Prerequisites: []string{"http-router"},
	Steps: []DemoStep{
		{
			Order:       1,
			Title:       "为什么需要 Context",
			Explanation: "原生的 http.ResponseWriter 和 *http.Request 使用起来比较繁琐，Context 封装了常用操作，提供更好的开发体验。",
			Code: `// 原生写法 - 繁琐
func handler(w http.ResponseWriter, r *http.Request) {
    // 获取参数
    name := r.URL.Query().Get("name")

    // 返回 JSON
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(200)
    json.NewEncoder(w).Encode(map[string]string{"name": name})
}

// 使用 Context 后 - 简洁
func handler(c *Context) {
    name := c.Query("name")
    c.JSON(200, map[string]string{"name": name})
}`,
			Expected: "理解 Context 简化代码的价值",
			Tips:     []string{"Context 是 Web 框架的核心抽象", "几乎所有框架都有 Context"},
		},
		{
			Order:       2,
			Title:       "定义 Context 结构",
			Explanation: "Context 持有请求和响应对象，以及一些辅助字段。",
			Code: `package main

import (
    "encoding/json"
    "net/http"
)

type Context struct {
    Writer  http.ResponseWriter
    Request *http.Request

    // 路由参数
    Params map[string]string

    // 中间件相关
    handlers []HandlerFunc
    index    int

    // 通用存储
    Keys map[string]interface{}
}

type HandlerFunc func(*Context)

func NewContext(w http.ResponseWriter, r *http.Request) *Context {
    return &Context{
        Writer:  w,
        Request: r,
        Params:  make(map[string]string),
        index:   -1,
        Keys:    make(map[string]interface{}),
    }
}`,
			Expected: "创建基础的 Context 结构",
			Tips:     []string{"index 用于中间件链控制", "Keys 用于在中间件间传递数据"},
		},
		{
			Order:       3,
			Title:       "实现请求参数方法",
			Explanation: "封装常用的参数获取方法。",
			Code: `// 获取路由参数 /users/:id
func (c *Context) Param(key string) string {
    return c.Params[key]
}

// 获取查询参数 ?name=xxx
func (c *Context) Query(key string) string {
    return c.Request.URL.Query().Get(key)
}

// 获取带默认值的查询参数
func (c *Context) DefaultQuery(key, defaultValue string) string {
    if value := c.Query(key); value != "" {
        return value
    }
    return defaultValue
}

// 获取表单参数
func (c *Context) PostForm(key string) string {
    return c.Request.FormValue(key)
}

// 绑定 JSON 请求体
func (c *Context) BindJSON(obj interface{}) error {
    return json.NewDecoder(c.Request.Body).Decode(obj)
}

// 获取请求头
func (c *Context) GetHeader(key string) string {
    return c.Request.Header.Get(key)
}`,
			RunCommand: "go run main.go",
			Expected:   "可以方便地获取各种请求参数",
			Tips:       []string{"Bind 系列方法用于数据绑定", "实际框架还支持 XML、YAML 等"},
		},
		{
			Order:       4,
			Title:       "实现响应方法",
			Explanation: "封装常用的响应输出方法。",
			Code: `// 设置响应状态码
func (c *Context) Status(code int) {
    c.Writer.WriteHeader(code)
}

// 设置响应头
func (c *Context) SetHeader(key, value string) {
    c.Writer.Header().Set(key, value)
}

// 返回字符串
func (c *Context) String(code int, format string, values ...interface{}) {
    c.SetHeader("Content-Type", "text/plain; charset=utf-8")
    c.Status(code)
    fmt.Fprintf(c.Writer, format, values...)
}

// 返回 JSON
func (c *Context) JSON(code int, obj interface{}) {
    c.SetHeader("Content-Type", "application/json; charset=utf-8")
    c.Status(code)
    encoder := json.NewEncoder(c.Writer)
    encoder.SetIndent("", "  ") // 美化输出
    encoder.Encode(obj)
}

// 返回 HTML
func (c *Context) HTML(code int, html string) {
    c.SetHeader("Content-Type", "text/html; charset=utf-8")
    c.Status(code)
    c.Writer.Write([]byte(html))
}

// 重定向
func (c *Context) Redirect(code int, url string) {
    http.Redirect(c.Writer, c.Request, url, code)
}`,
			Expected: "可以方便地输出各种格式响应",
			Tips:     []string{"记得设置正确的 Content-Type", "状态码要在写入 body 前设置"},
		},
		{
			Order:       5,
			Title:       "中间件链支持",
			Explanation: "Context 需要支持中间件链的执行控制。",
			Code: `// Next 执行下一个处理函数
func (c *Context) Next() {
    c.index++
    for c.index < len(c.handlers) {
        c.handlers[c.index](c)
        c.index++
    }
}

// Abort 终止后续处理
func (c *Context) Abort() {
    c.index = len(c.handlers)
}

// AbortWithStatus 终止并返回状态码
func (c *Context) AbortWithStatus(code int) {
    c.Status(code)
    c.Abort()
}

// AbortWithJSON 终止并返回 JSON
func (c *Context) AbortWithJSON(code int, obj interface{}) {
    c.JSON(code, obj)
    c.Abort()
}

// Set/Get 在中间件间传递数据
func (c *Context) Set(key string, value interface{}) {
    c.Keys[key] = value
}

func (c *Context) Get(key string) (interface{}, bool) {
    value, exists := c.Keys[key]
    return value, exists
}

func (c *Context) MustGet(key string) interface{} {
    if value, exists := c.Get(key); exists {
        return value
    }
    panic("Key not found: " + key)
}`,
			Expected: "Context 支持中间件链控制",
			Tips:     []string{"Next() 是洋葱模型的关键", "Abort 不会立即返回，只是设置 index"},
		},
	},
	Exercises: []Exercise{
		{
			Question: "如何实现 c.ShouldBindJSON 这样的软绑定（出错不 panic）？",
			Hints:    []string{"返回 error 而不是 panic", "让调用者决定如何处理错误"},
			Answer:   "直接返回 json.Decode 的 error，让调用者自己处理错误情况",
		},
		{
			Question: "如何支持从 Context 获取类型安全的值？",
			Hints:    []string{"泛型", "类型断言"},
			Answer:   "可以使用泛型 func Get[T any](c *Context, key string) T 或提供类型断言辅助方法",
		},
	},
}
