# Rebuild - 核心功能技术实现思路

> 版本: 1.0.0
> 更新时间: 2024-12

## 目录

1. [整体架构](#一整体架构)
2. [项目分析模块](#二项目分析模块-analyzer)
3. [跨语言分析模块](#三跨语言分析模块-crosslang)
4. [技术提取模块](#四技术提取模块-extractor)
5. [Demo 学习模块](#五demo-学习模块-demo)
6. [脚手架生成模块](#六脚手架生成模块-generator)
7. [成就系统模块](#七成就系统模块-achievement)
8. [用户体验模块](#八用户体验模块)
9. [数据流设计](#九数据流设计)

---

## 一、整体架构

### 1.1 系统架构图

```mermaid
graph TB
    subgraph "用户界面层"
        CLI[CLI 命令行]
        TUI[TUI 终端界面]
        Wizard[交互向导]
    end

    subgraph "业务逻辑层"
        Analyzer[项目分析器]
        CrossLang[跨语言分析器]
        Extractor[技术提取器]
        Demo[Demo 运行器]
        Generator[脚手架生成器]
        Achievement[成就管理器]
    end

    subgraph "基础设施层"
        Output[输出格式化]
        Errors[错误处理]
        Version[版本管理]
        Storage[数据存储]
    end

    CLI --> Analyzer
    CLI --> CrossLang
    CLI --> Demo
    CLI --> Generator
    CLI --> Achievement
    TUI --> Demo
    Wizard --> Analyzer
    Wizard --> Generator

    Analyzer --> Output
    CrossLang --> Analyzer
    Extractor --> Analyzer
    Demo --> Achievement
    Demo --> Storage
    Achievement --> Storage
    Generator --> Output

    Errors --> Output
```

### 1.2 目录结构

```
internal/
├── analyzer/          # 项目分析
│   ├── analyzer.go    # 核心分析逻辑
│   ├── detector.go    # 语言/类型检测
│   ├── remote.go      # 远程项目处理
│   └── types.go       # 数据类型定义
├── crosslang/         # 跨语言分析
│   ├── analyzer.go    # 跨语言分析器
│   ├── python_go.go   # Python→Go 映射
│   ├── javascript_go.go # JS→Go 映射
│   └── types.go       # 数据类型定义
├── extractor/         # 技术提取
│   ├── extractor.go   # 提取逻辑
│   └── types.go       # 数据类型定义
├── demo/              # Demo 学习
│   ├── runner.go      # Demo 运行器
│   ├── registry.go    # Demo 注册表
│   ├── demos_*.go     # 具体 Demo 定义
│   └── types.go       # 数据类型定义
├── generator/         # 脚手架生成
│   ├── generator.go   # 生成逻辑
│   ├── templates.go   # 模板定义
│   └── types.go       # 数据类型定义
├── achievement/       # 成就系统
│   ├── manager.go     # 成就管理器
│   ├── achievements.go # 成就定义
│   └── types.go       # 数据类型定义
├── output/            # 输出格式化
├── errors/            # 错误处理
├── wizard/            # 交互向导
├── tui/               # TUI 界面
└── version/           # 版本信息
```

### 1.3 核心设计原则

```mermaid
graph LR
    A[单一职责] --> B[每个模块专注一个功能]
    C[依赖倒置] --> D[高层模块不依赖低层实现]
    E[开���原则] --> F[对扩展开放,对修改关闭]
    G[接口隔离] --> H[细粒度接口定义]
```

---

## 二、项目分析模块 (Analyzer)

### 2.1 核心流程

```mermaid
sequenceDiagram
    participant User as 用户
    participant CLI as CLI
    participant Analyzer as 分析器
    participant Detector as 检测器
    participant Remote as 远程处理器

    User->>CLI: rebuild analyze <path>
    CLI->>Analyzer: Analyze(path)

    alt 远程 URL
        Analyzer->>Remote: Clone(url)
        Remote-->>Analyzer: localPath
    end

    Analyzer->>Detector: DetectLanguage(path)
    Detector-->>Analyzer: language

    Analyzer->>Detector: DetectProjectType(path)
    Detector-->>Analyzer: projectType

    Analyzer->>Analyzer: ParseDependencies()
    Analyzer->>Analyzer: AnalyzeModules()
    Analyzer->>Analyzer: DetectPatterns()
    Analyzer->>Analyzer: CalculateComplexity()

    Analyzer-->>CLI: AnalysisResult
    CLI-->>User: 格式化输出
```

### 2.2 语言检测算法

```mermaid
flowchart TD
    A[开始检测] --> B{检查特征文件}

    B -->|go.mod| C[Go]
    B -->|package.json| D{检查 tsconfig}
    B -->|requirements.txt| E[Python]
    B -->|Cargo.toml| F[Rust]
    B -->|pom.xml| G[Java]

    D -->|存在| H[TypeScript]
    D -->|不存在| I[JavaScript]

    B -->|无特征文件| J[统计文件扩展名]
    J --> K[返回最多的语言]

    C & E & F & G & H & I & K --> L[返回结果]
```

**实现思路：**

```go
// 语言检测优先级
type LanguageDetector struct {
    // 特征文件映射
    signatureFiles map[string]Language
    // 扩展名映射
    extensionMap map[string]Language
}

func (d *LanguageDetector) Detect(projectPath string) Language {
    // 1. 优先检查特征文件
    for file, lang := range d.signatureFiles {
        if fileExists(filepath.Join(projectPath, file)) {
            return lang
        }
    }

    // 2. 统计文件扩展名
    extCount := countExtensions(projectPath)
    return getMostFrequent(extCount)
}
```

### 2.3 项目类型识别

```mermaid
graph TB
    A[项目路径] --> B[扫描目录结构]
    B --> C{特征匹配}

    C -->|routes/views/templates| D[Web]
    C -->|cmd/main+cobra| E[CLI]
    C -->|Dockerfile+namespace| F[Container]
    C -->|storage/index/wal| G[Database]
    C -->|lib/pkg/无main| H[Library]
    C -->|其他| I[Unknown]

    D & E & F & G & H & I --> J[返回类型]
```

**实现思路：**

```go
// 项目类型检测规则
type TypeRule struct {
    Type     ProjectType
    Required []string  // 必须存在的目录/文件
    Optional []string  // 可选的目录/文件
    Score    int       // 匹配分数
}

var typeRules = []TypeRule{
    {
        Type:     TypeWeb,
        Required: []string{"routes", "handlers"},
        Optional: []string{"views", "templates", "static"},
    },
    {
        Type:     TypeContainer,
        Required: []string{"Dockerfile"},
        Optional: []string{"namespace", "cgroup", "overlay"},
    },
    // ...
}

func DetectType(path string) ProjectType {
    scores := make(map[ProjectType]int)
    for _, rule := range typeRules {
        score := calculateScore(path, rule)
        scores[rule.Type] = score
    }
    return getHighestScore(scores)
}
```

### 2.4 依赖解析

```mermaid
graph LR
    subgraph "依赖文件"
        A1[go.mod]
        A2[requirements.txt]
        A3[package.json]
        A4[Cargo.toml]
        A5[pom.xml]
    end

    subgraph "解析器"
        B1[GoModParser]
        B2[PipParser]
        B3[NpmParser]
        B4[CargoParser]
        B5[MavenParser]
    end

    A1 --> B1
    A2 --> B2
    A3 --> B3
    A4 --> B4
    A5 --> B5

    B1 & B2 & B3 & B4 & B5 --> C[统一依赖格式]
```

**统一依赖结构：**

```go
type Dependency struct {
    Name        string
    Version     string
    Type        string  // direct, dev, optional
    Description string
}

// 解析器接口
type DependencyParser interface {
    Parse(filePath string) ([]Dependency, error)
    Supports(fileName string) bool
}
```

### 2.5 复杂度计算

```mermaid
graph TD
    A[复杂度评估] --> B[代码量]
    A --> C[依赖数量]
    A --> D[目录深度]
    A --> E[模块数量]

    B --> B1[统计代码行数]
    C --> C1[统计依赖项]
    D --> D1[计算目录层级]
    E --> E1[识别模块边界]

    B1 & C1 & D1 & E1 --> F[加权计算]
    F --> G[复杂度分数 1-10]
```

**计算公式：**

```go
func CalculateComplexity(project *Project) int {
    // 各指标权重
    weights := map[string]float64{
        "lines":    0.3,  // 代码行数
        "deps":     0.25, // 依赖数量
        "depth":    0.2,  // 目录深度
        "modules":  0.25, // 模块数量
    }

    scores := map[string]float64{
        "lines":   normalize(project.LineCount, 1000, 100000),
        "deps":    normalize(len(project.Dependencies), 5, 100),
        "depth":   normalize(project.MaxDepth, 3, 10),
        "modules": normalize(len(project.Modules), 3, 20),
    }

    total := 0.0
    for key, weight := range weights {
        total += scores[key] * weight
    }

    return int(total * 10) // 转换为 1-10 分数
}
```

---

## 三、跨语言分析模块 (CrossLang)

### 3.1 核心架构

```mermaid
graph TB
    subgraph "跨语言分析器"
        A[CrossLangAnalyzer]
        A --> B[语言特性分析]
        A --> C[库映射引擎]
        A --> D[陷阱检测器]
        A --> E[建议生成器]
    end

    subgraph "语言适配器"
        F[PythonToGo]
        G[JavaScriptToGo]
        H[JavaToGo]
    end

    B --> F & G & H
    C --> F & G & H
    D --> F & G & H
```

### 3.2 库映射策略

```mermaid
sequenceDiagram
    participant Analyzer as 分析器
    participant Mapper as 映射引擎
    participant DB as 映射数据库

    Analyzer->>Mapper: 查询映射(sourceLib, targetLang)
    Mapper->>DB: 精确匹配

    alt 精确匹配成功
        DB-->>Mapper: 返回映射
    else 无精确匹配
        Mapper->>DB: 功能相似匹配
        DB-->>Mapper: 返回候选列表
        Mapper->>Mapper: 评分排序
    end

    Mapper-->>Analyzer: LibraryMapping
```

**映射数据结构：**

```go
type LibraryMapping struct {
    SourceLib    string   // 源库名
    TargetLib    string   // 目标库名 (推荐)
    Alternatives []string // 备选方案
    Similarity   float64  // 相似度 0-1
    Notes        string   // 迁移注意事项
    CodeExample  string   // 代码示例
}

// 映射规则定义
var pythonToGoMappings = map[string]LibraryMapping{
    "flask": {
        SourceLib:    "flask",
        TargetLib:    "github.com/gin-gonic/gin",
        Alternatives: []string{"echo", "fiber", "chi"},
        Similarity:   0.85,
        Notes:        "装饰器路由需改为显式注册",
    },
    "requests": {
        SourceLib:  "requests",
        TargetLib:  "net/http",
        Similarity: 0.9,
        Notes:      "Go 标准库已足够强大",
    },
    // ...
}
```

### 3.3 语法差异分析

```mermaid
graph LR
    subgraph "Python 特性"
        P1[装饰器]
        P2[列表推导式]
        P3[动态类型]
        P4[异常处理]
        P5[GIL]
    end

    subgraph "Go 对应"
        G1[显式包装函数]
        G2[for 循环]
        G3[静态类型+接口]
        G4[error 返回值]
        G5[goroutine]
    end

    P1 --> G1
    P2 --> G2
    P3 --> G3
    P4 --> G4
    P5 --> G5
```

**差异检测实现：**

```go
type SyntaxDifference struct {
    Feature     string
    SourceWay   string
    TargetWay   string
    Difficulty  int    // 1-5
    Example     string
    Suggestion  string
}

func AnalyzeSyntaxDifferences(source, target Language) []SyntaxDifference {
    key := fmt.Sprintf("%s_%s", source, target)
    return syntaxDiffDB[key]
}
```

### 3.4 陷阱检测

```mermaid
flowchart TD
    A[代码分析] --> B{检测模式}

    B -->|错误处理| C[异常vs错误值]
    B -->|并发模型| D[线程vs协程]
    B -->|内存管理| E[GC差异]
    B -->|类型系统| F[动态vs静态]
    B -->|空值处理| G[None vs nil]

    C & D & E & F & G --> H[生成警告]
    H --> I[严重程度评估]
    I --> J[陷阱报告]
```

**陷阱数据结构：**

```go
type Pitfall struct {
    ID          string
    Name        string
    Severity    int    // 1-5
    Description string
    Example     string
    Advice      string
    Category    string // error-handling, concurrency, type-system, etc.
}

// 常见陷阱库
var commonPitfalls = map[string][]Pitfall{
    "python_go": {
        {
            ID:          "exception-to-error",
            Name:        "异常处理变化",
            Severity:    4,
            Description: "Python 的 try/except 在 Go 中变为显式错误检查",
            Advice:      "每个可能出错的函数调用都需要检查 error 返回值",
        },
        // ...
    },
}
```

---

## 四、技术提取模块 (Extractor)

### 4.1 提取流程

```mermaid
sequenceDiagram
    participant CLI
    participant Extractor as 提取器
    participant Analyzer as 分析器
    participant Ranker as 排序器

    CLI->>Analyzer: Analyze(path)
    Analyzer-->>CLI: AnalysisResult

    CLI->>Extractor: Extract(analysisResult)
    Extractor->>Extractor: 识别技术点
    Extractor->>Extractor: 分类技术点
    Extractor->>Ranker: 评估难度和时间
    Ranker-->>Extractor: 排序后的技术点
    Extractor->>Extractor: 生成学习路径
    Extractor-->>CLI: ExtractionResult
```

### 4.2 技术点识别

```mermaid
graph TB
    A[分析结果] --> B[技术识别器]

    B --> C{识别来源}
    C -->|依赖分析| D[从依赖推断技术]
    C -->|模块分析| E[从模块名推断]
    C -->|代码分析| F[从代码模式推断]

    D --> G[技术点列表]
    E --> G
    F --> G

    G --> H[去重合并]
    H --> I[技术点集合]
```

**识别规则：**

```go
type TechRule struct {
    Name        string
    Category    string
    Indicators  []string  // 识别指标
    Weight      float64   // 权重
}

var techRules = []TechRule{
    {
        Name:       "Linux Namespace",
        Category:   "container",
        Indicators: []string{"syscall.CLONE_NEWNS", "CLONE_NEWPID", "namespace"},
        Weight:     1.0,
    },
    {
        Name:       "HTTP Router",
        Category:   "web",
        Indicators: []string{"http.HandleFunc", "mux", "router", "routes"},
        Weight:     0.8,
    },
    // ...
}

func IdentifyTechnologies(result *AnalysisResult) []Technology {
    var techs []Technology
    for _, rule := range techRules {
        if matchesRule(result, rule) {
            techs = append(techs, Technology{
                Name:     rule.Name,
                Category: rule.Category,
            })
        }
    }
    return deduplicate(techs)
}
```

### 4.3 学习路径生成

```mermaid
graph TD
    A[技术点列表] --> B[构建依赖图]
    B --> C[拓扑排序]
    C --> D[难度分组]

    D --> E[基础技术]
    D --> F[进阶技术]
    D --> G[高级技术]

    E --> H[学习路径]
    F --> H
    G --> H
```

**路径生成算法：**

```go
type TechNode struct {
    Tech         Technology
    Dependencies []string
    Difficulty   int
}

func GenerateLearningPath(techs []Technology) []string {
    // 1. 构建依赖图
    graph := buildDependencyGraph(techs)

    // 2. 拓扑排序
    sorted := topologicalSort(graph)

    // 3. 按难度分层
    layers := groupByDifficulty(sorted)

    // 4. 生成路径描述
    var path []string
    for level, layer := range layers {
        for _, tech := range layer {
            path = append(path, fmt.Sprintf("Level %d: %s", level+1, tech.Name))
        }
    }
    return path
}
```

---

## 五、Demo 学习模块 (Demo)

### 5.1 核心架构

```mermaid
graph TB
    subgraph "Demo 系统"
        A[Runner 运行器]
        B[Registry 注册表]
        C[Progress 进度管理]
        D[Achievement 成就集成]
    end

    subgraph "Demo 定义"
        E[容器 Demos]
        F[Web Demos]
        G[CLI Demos]
    end

    A --> B
    A --> C
    A --> D
    B --> E & F & G
```

### 5.2 Demo 数据结构

```mermaid
classDiagram
    class Demo {
        +string ID
        +string Title
        +string Goal
        +string TechID
        +int EstimatedMin
        +[]string Prerequisites
        +[]DemoStep Steps
    }

    class DemoStep {
        +int Order
        +string Title
        +string Explanation
        +string Code
        +string RunCommand
        +string Expected
        +string Hint
    }

    class UserProgress {
        +string CurrentDemo
        +int CurrentStep
        +[]string CompletedDemos
        +[]string UnlockedTechs
        +int TotalTime
    }

    Demo "1" --> "*" DemoStep
    UserProgress "1" --> "*" Demo
```

### 5.3 进度管理

```mermaid
sequenceDiagram
    participant User as 用户
    participant Runner as 运行器
    participant Progress as 进度管理
    participant Storage as 存储

    User->>Runner: StartDemo(id)
    Runner->>Progress: 检查前置条件
    Progress->>Storage: 读取进度
    Storage-->>Progress: UserProgress

    alt 前置条件满足
        Progress-->>Runner: OK
        Runner->>Progress: 设置当前 Demo
        Progress->>Storage: 保存进度
        Runner-->>User: 返回第一步
    else 前置不满足
        Progress-->>Runner: 错误
        Runner-->>User: 提示先完成前置
    end
```

### 5.4 Demo 注册机制

```go
// Demo 注册表
type Registry struct {
    demos map[string]*Demo
}

func NewRegistry() *Registry {
    r := &Registry{
        demos: make(map[string]*Demo),
    }
    // 注册所有 Demo
    r.registerContainerDemos()
    r.registerWebDemos()
    r.registerCliDemos()
    return r
}

// 注册容器相关 Demo
func (r *Registry) registerContainerDemos() {
    r.Register(&Demo{
        ID:           "linux-namespace",
        Title:        "Linux Namespace 进程隔离",
        Goal:         "理解进程隔离原理",
        TechID:       "namespace",
        EstimatedMin: 30,
        Steps: []DemoStep{
            {
                Order:       1,
                Title:       "创建 UTS Namespace",
                Explanation: "UTS Namespace 隔离主机名...",
                Code:        `cmd := exec.Command("/bin/sh")
cmd.SysProcAttr = &syscall.SysProcAttr{
    Cloneflags: syscall.CLONE_NEWUTS,
}`,
                RunCommand: "go run main.go",
                Expected:   "进入新的 namespace",
            },
            // 更多步骤...
        },
    })
}
```

### 5.5 完成检测与成就触发

```mermaid
sequenceDiagram
    participant Runner as 运行器
    participant Progress as 进度管理
    participant Achievement as 成就管理器
    participant Storage as 存储

    Runner->>Runner: CompleteCurrentDemo(timeSpent)
    Runner->>Progress: 标记完成
    Progress->>Progress: 解锁技术点
    Progress->>Storage: 保存进度

    Runner->>Achievement: CheckAndUnlock("demo_completed", timeSpent)
    Achievement->>Achievement: 检查 Demo 成就
    Achievement->>Achievement: 检查时间成就
    Achievement->>Achievement: 检查连续成就
    Achievement->>Storage: 保存成就

    Achievement-->>Runner: []已解锁成就
    Runner-->>Runner: 显示成就通知
```

---

## 六、脚手架生成模块 (Generator)

### 6.1 生成流程

```mermaid
flowchart TD
    A[选择模板] --> B[加载模板定义]
    B --> C[收集配置参数]
    C --> D[解析模板文件]
    D --> E[变量替换]
    E --> F[创建目录结构]
    F --> G[写入文件]
    G --> H[后处理]
    H --> I[生成报告]
```

### 6.2 模板系统

```mermaid
graph TB
    subgraph "模板定义"
        A[Template]
        A --> A1[ID]
        A --> A2[Name]
        A --> A3[Description]
        A --> A4[RequiredTechs]
        A --> A5[FileTemplates]
    end

    subgraph "文件模板"
        B[FileTemplate]
        B --> B1[Path 模板]
        B --> B2[Content 模板]
        B --> B3[Description]
    end

    A5 --> B
```

**模板结构定义：**

```go
type Template struct {
    ID            string
    Name          string
    Description   string
    RequiredTechs []string
    Files         []FileTemplate
    PostCommands  []string  // 生成后执行的命令
}

type FileTemplate struct {
    PathTemplate    string  // 支持变量: {{.ProjectName}}
    ContentTemplate string  // 支持变量替换
    Description     string
}

// 模板变量
type TemplateVars struct {
    ProjectName string
    ModulePath  string
    Author      string
    Year        int
    // ...
}
```

### 6.3 变量替换引擎

```mermaid
sequenceDiagram
    participant Generator as 生成器
    participant Parser as 模板解析器
    participant Writer as 文件写入器

    Generator->>Parser: 加载模板内容
    Parser->>Parser: 解析变量占位符
    Generator->>Parser: 传入变量值
    Parser->>Parser: 执行替换
    Parser-->>Generator: 渲染后内容
    Generator->>Writer: 写入文件
```

**替换实现：**

```go
func RenderTemplate(tmpl string, vars TemplateVars) (string, error) {
    t, err := template.New("").Parse(tmpl)
    if err != nil {
        return "", err
    }

    var buf bytes.Buffer
    if err := t.Execute(&buf, vars); err != nil {
        return "", err
    }

    return buf.String(), nil
}
```

### 6.4 内置模板示例

```go
var templates = map[string]*Template{
    "mini-docker": {
        ID:            "mini-docker",
        Name:          "Mini Docker",
        Description:   "简化版容器运行时",
        RequiredTechs: []string{"namespace", "cgroup", "overlay"},
        Files: []FileTemplate{
            {
                PathTemplate:    "{{.ProjectName}}/main.go",
                ContentTemplate: miniDockerMain,
                Description:     "主入口文件",
            },
            {
                PathTemplate:    "{{.ProjectName}}/container/container.go",
                ContentTemplate: containerCode,
                Description:     "容器核心逻辑",
            },
            // ...
        },
    },
}
```

---

## 七、成就系统模块 (Achievement)

### 7.1 系统架构

```mermaid
graph TB
    subgraph "成就管理器"
        A[Manager]
        A --> B[成就检测]
        A --> C[解锁逻辑]
        A --> D[持久化]
        A --> E[展示层]
    end

    subgraph "成就定义"
        F[AllAchievements]
        F --> F1[学习成就]
        F --> F2[探索成就]
        F --> F3[精通成就]
        F --> F4[坚持成就]
        F --> F5[特殊成就]
    end

    subgraph "用户数据"
        G[UserAchievements]
        G --> G1[已解锁列表]
        G --> G2[总点数]
        G --> G3[连续天数]
        G --> G4[统计数据]
    end

    A --> F
    A --> G
```

### 7.2 成就检测流程

```mermaid
flowchart TD
    A[事件触发] --> B{事件类型}

    B -->|demo_completed| C[检查 Demo 成就]
    B -->|analysis_completed| D[检查分析成就]
    B -->|project_generated| E[检查生成成就]
    B -->|crosslang_used| F[检查跨语言成就]

    C --> G[更新统计]
    D --> G
    E --> G
    F --> G

    G --> H[检查通用成就]
    H --> I{是否解锁新成就?}

    I -->|是| J[添加到已解锁]
    I -->|是| K[增加点数]
    I -->|是| L[保存数据]
    I -->|是| M[显示通知]

    I -->|否| N[结束]
    J & K & L & M --> N
```

### 7.3 成就条件系统

```go
// 成就条件类型
type ConditionType string

const (
    ConditionCount    ConditionType = "count"     // 计数条件
    ConditionTime     ConditionType = "time"      // 时间条件
    ConditionStreak   ConditionType = "streak"    // 连续条件
    ConditionSpecial  ConditionType = "special"   // 特殊条件
)

// 检查函数映射
var conditionCheckers = map[string]func(*UserAchievements, interface{}) bool{
    "demo_count": func(ua *UserAchievements, target interface{}) bool {
        return ua.Stats.TotalDemosCompleted >= target.(int)
    },
    "streak_days": func(ua *UserAchievements, target interface{}) bool {
        return ua.CurrentStreak >= target.(int)
    },
    "time_range": func(ua *UserAchievements, params interface{}) bool {
        p := params.(map[string]int)
        hour := time.Now().Hour()
        return hour >= p["start"] && hour < p["end"]
    },
    // ...
}
```

### 7.4 连续天数追踪

```mermaid
stateDiagram-v2
    [*] --> 首次活跃: lastActive.IsZero()
    首次活跃 --> streak=1

    streak=1 --> 检查间隔: 下次活跃
    检查间隔 --> 同一天: diff=0
    检查间隔 --> 连续天: diff=1
    检查间隔 --> 断开: diff>1

    同一天 --> 保持不变
    连续天 --> streak++
    断开 --> streak=1

    保持不变 --> 检查间隔
    streak++ --> 检查间隔
    streak=1 --> 检查间隔
```

**实现代码：**

```go
func (m *Manager) updateStreak() {
    now := time.Now()
    lastActive := m.achievements.LastActive

    if lastActive.IsZero() {
        m.achievements.CurrentStreak = 1
    } else {
        lastDay := lastActive.Truncate(24 * time.Hour)
        today := now.Truncate(24 * time.Hour)
        diff := today.Sub(lastDay).Hours() / 24

        switch {
        case diff == 1:  // 连续天
            m.achievements.CurrentStreak++
            if m.achievements.CurrentStreak > m.achievements.Stats.LongestStreak {
                m.achievements.Stats.LongestStreak = m.achievements.CurrentStreak
            }
        case diff > 1:  // 断了
            m.achievements.CurrentStreak = 1
        // diff == 0: 同一天，不处理
        }
    }

    m.achievements.LastActive = now
}
```

---

## 八、用户体验模块

### 8.1 进度显示系统

```mermaid
graph TB
    subgraph "进度组件"
        A[TaskProgress]
        B[AnalysisProgress]
        C[Spinner]
    end

    subgraph "渲染层"
        D[ANSI 颜色]
        E[Unicode 字符]
        F[终端清屏]
    end

    A --> D & E & F
    B --> D & E & F
    C --> D & E & F
```

**进度条实现：**

```go
type TaskProgress struct {
    steps       []string
    current     int
    completed   map[int]bool
    startTime   time.Time
    spinnerIdx  int
    mu          sync.Mutex
}

func (p *TaskProgress) Render() string {
    var buf strings.Builder

    // 渲染已完成步骤
    for i, step := range p.steps {
        if p.completed[i] {
            buf.WriteString(fmt.Sprintf("%s✓%s %s\n", Green, Reset, step))
        } else if i == p.current {
            spinner := spinnerFrames[p.spinnerIdx % len(spinnerFrames)]
            buf.WriteString(fmt.Sprintf("%s%s%s %s\n", Yellow, spinner, Reset, step))
        } else {
            buf.WriteString(fmt.Sprintf("%s○%s %s\n", Dim, Reset, step))
        }
    }

    return buf.String()
}
```

### 8.2 表格系统

```mermaid
classDiagram
    class Table {
        +[]string Headers
        +[][]string Rows
        +string HeaderColor
        +Print()
    }

    class CompactTable {
        +[]string Headers
        +[][]string Rows
        +Print()
    }

    class KeyValueTable {
        +[]KVPair Pairs
        +Add(key, value)
        +Print()
    }
```

**表格渲染：**

```go
func (t *Table) Print() {
    // 计算列宽
    widths := t.calculateWidths()

    // 渲染表头
    t.printHeader(widths)

    // 渲染分隔线
    t.printSeparator(widths)

    // 渲染数据行
    for _, row := range t.Rows {
        t.printRow(row, widths)
    }

    // 渲染底部边框
    t.printBottom(widths)
}

// 处理中文字符宽度
func displayWidth(s string) int {
    width := 0
    for _, r := range s {
        if r > 127 {
            width += 2  // 中文字符占 2 个位置
        } else {
            width += 1
        }
    }
    return width
}
```

### 8.3 错误处理系统

```mermaid
flowchart TD
    A[原始错误] --> B{错误类型判断}

    B -->|路径错误| C[HandlePathError]
    B -->|网络错误| D[HandleNetworkError]
    B -->|Git错误| E[HandleGitError]
    B -->|Demo错误| F[HandleDemoError]
    B -->|其他| G[Wrap]

    C & D & E & F & G --> H[AppError]
    H --> I[添加建议]
    I --> J[添加修复命令]
    J --> K[格式化输出]
```

**错误结构：**

```go
type AppError struct {
    Type       ErrorType
    Message    string
    Cause      error
    Suggestion string
    Command    string
}

func (e *AppError) Print() {
    fmt.Printf("\n  %s✗ 错误%s\n", BrightRed, Reset)
    fmt.Printf("  %s\n", e.Message)

    if e.Cause != nil {
        fmt.Printf("\n  %s原因:%s %s\n", Dim, Reset, e.Cause.Error())
    }

    if e.Suggestion != "" {
        fmt.Printf("\n  %s💡 建议:%s %s\n", BrightYellow, Reset, e.Suggestion)
    }

    if e.Command != "" {
        fmt.Printf("\n  %s运行以下命令修复:%s\n", Dim, Reset)
        fmt.Printf("    %s%s%s\n", BrightCyan, e.Command, Reset)
    }
}
```

---

## 九、数据流设计

### 9.1 整体数据流

```mermaid
flowchart LR
    subgraph "输入层"
        A1[CLI 参数]
        A2[用户交互]
        A3[配置文件]
    end

    subgraph "处理层"
        B1[Analyzer]
        B2[CrossLang]
        B3[Extractor]
        B4[Demo Runner]
        B5[Generator]
    end

    subgraph "存储层"
        C1[~/.rebuild/progress.json]
        C2[~/.rebuild/achievements.json]
    end

    subgraph "输出层"
        D1[终端输出]
        D2[生成的文件]
    end

    A1 & A2 --> B1 & B2 & B3 & B4 & B5
    B1 --> B2
    B1 --> B3
    B4 --> C1 & C2
    B1 & B2 & B3 & B4 --> D1
    B5 --> D2
```

### 9.2 存储数据结构

```mermaid
erDiagram
    PROGRESS {
        string current_demo
        int current_step
        array completed_demos
        array unlocked_techs
        int total_time
        map step_progress
    }

    ACHIEVEMENTS {
        array unlocked
        int total_points
        int current_streak
        datetime last_active
        object stats
    }

    STATS {
        int total_demos_completed
        int total_time_spent
        int techs_unlocked
        int longest_streak
        datetime first_demo_date
        int analysis_count
        int projects_generated
    }

    ACHIEVEMENTS ||--|| STATS : contains
```

### 9.3 JSON 存储格式

```json
// ~/.rebuild/progress.json
{
  "current_demo": "",
  "current_step": 0,
  "completed_demos": ["linux-namespace", "http-router"],
  "unlocked_techs": ["namespace", "router"],
  "total_time": 55,
  "step_progress": {
    "linux-namespace": 5,
    "http-router": 4
  }
}

// ~/.rebuild/achievements.json
{
  "unlocked": [
    {"achievement_id": "first-demo", "unlocked_at": "2024-12-01T10:30:00Z"},
    {"achievement_id": "demo-3", "unlocked_at": "2024-12-02T14:20:00Z"}
  ],
  "total_points": 35,
  "current_streak": 2,
  "last_active": "2024-12-02T14:20:00Z",
  "stats": {
    "total_demos_completed": 3,
    "total_time_spent": 55,
    "techs_unlocked": 2,
    "longest_streak": 2,
    "analysis_count": 5,
    "projects_generated": 1
  }
}
```

---

## 附录

### A. 技术栈

| 组件 | 技术 | 说明 |
|------|------|------|
| 语言 | Go 1.21+ | 主开发语言 |
| CLI 框架 | 标准库 | 简单命令解析 |
| TUI 框架 | Bubble Tea | 终端 UI |
| 数据存储 | JSON 文件 | 轻量级持久化 |
| 模板引擎 | text/template | 代码生成 |

### B. 扩展点

1. **新增语言支持**
   - 实现 `DependencyParser` 接口
   - 添加语言检测规则

2. **新增 Demo**
   - 在 `registry.go` 中注册
   - 创建 `demos_xxx.go` 定义内容

3. **新增模板**
   - 在 `templates.go` 中定义
   - 添加文件模板内容

4. **新增成就**
   - 在 `achievements.go` 中定义
   - 添加检测逻辑

### C. 性能考虑

- 大型项目分析：使用并发扫描
- 进度保存：防抖处理，避免频繁 IO
- 模板渲染：预编译模板
