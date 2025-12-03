# Rebuild - 功能列表文档

> 版本: 1.0.0
> 更新时间: 2024-12

## 概述

Rebuild 是一个帮助开发者从零学习和仿写开源项目的工具，提供项目分析、跨语言迁移指导、Demo 驱动学习和脚手架生成等功能。

```mermaid
mindmap
  root((Rebuild))
    项目分析
      语言检测
      类型识别
      依赖分析
      复杂度评估
    跨语言迁移
      库映射
      语法差异
      陷阱提醒
    Demo学习
      分步教程
      代码验证
      进度追踪
    脚手架生成
      模板系统
      代码生成
    用户体验
      交互向导
      成就系统
      进度可视化
```

---

## 功能模块总览

| 模块 | 功能 | 命令 | 状态 |
|------|------|------|------|
| 项目分析 | 分析项目结构和技术栈 | `rebuild analyze` | ✅ 完成 |
| 跨语言分析 | 多语言迁移指导 | `rebuild crosslang` | ✅ 完成 |
| 技术提取 | 提取核心技术点 | `rebuild extract` | ✅ 完成 |
| Demo 学习 | 交互式 Demo 教程 | `rebuild demo` | ✅ 完成 |
| 脚手架生成 | 项目模板生成 | `rebuild generate` | ✅ 完成 |
| 交互向导 | 引导式操作流程 | `rebuild wizard` | ✅ 完成 |
| 成就系统 | 游戏化激励 | `rebuild achievement` | ✅ 完成 |
| TUI 界面 | 终端图形界面 | `rebuild tui` | 🚧 开发中 |

---

## 一、项目分析模块 (Analyzer)

### 1.1 功能描述

自动分析本地或远程项目，识别编程语言、项目类型、依赖关系和设计模式。

### 1.2 功能列表

```mermaid
graph LR
    A[输入项目路径] --> B{本地/远程?}
    B -->|本地| C[直接分析]
    B -->|远程URL| D[Git Clone]
    D --> C
    C --> E[语言检测]
    C --> F[类型识别]
    C --> G[依赖分析]
    C --> H[模式识别]
    E & F & G & H --> I[生成报告]
```

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 语言检测 | 根据文件扩展名和特征文件识别主语言 | ✅ |
| 项目类型识别 | 识别 Web/CLI/Container/Database 等类型 | ✅ |
| 依赖分析 | 解析 go.mod/requirements.txt/package.json 等 | ✅ |
| 复杂度评估 | 基于代码量、依赖数等计算复杂度 | ✅ |
| 核心模块识别 | 识别项目的核心功能模块 | ✅ |
| 设计模式检测 | 识别常用设计模式 | ✅ |
| 远程项目克隆 | 支持 GitHub URL 自动克隆 | ✅ |
| 学习建议生成 | 基于分析结果生成学习建议 | ✅ |

### 1.3 支持的语言

| 语言 | 检测方式 | 依赖解析 |
|------|----------|----------|
| Go | go.mod, *.go | go.mod |
| Python | requirements.txt, *.py | requirements.txt, Pipfile |
| JavaScript | package.json, *.js | package.json |
| TypeScript | tsconfig.json, *.ts | package.json |
| Java | pom.xml, *.java | pom.xml, build.gradle |
| Rust | Cargo.toml, *.rs | Cargo.toml |

### 1.4 支持的项目类型

| 类型 | 特征文件/目录 | 示例项目 |
|------|---------------|----------|
| Web | routes/, views/, templates/ | Flask, Gin, Express |
| CLI | cmd/, main.go (cobra) | Docker CLI, kubectl |
| Container | Dockerfile, namespace | Docker, containerd |
| Database | storage/, index/, wal/ | Redis, SQLite |
| Library | lib/, pkg/, src/ | lodash, requests |

---

## 二、跨语言分析模块 (CrossLang)

### 2.1 功能描述

分析源项目语言特性，提供向目标语言迁移的指导建议。

### 2.2 功能列表

```mermaid
graph TB
    A[源项目] --> B[语言特性分析]
    B --> C{目标语言}
    C -->|Go| D[Python→Go 映射]
    C -->|Go| E[JS→Go 映射]
    C -->|Go| F[Java→Go 映射]
    D & E & F --> G[库映射建议]
    D & E & F --> H[语法差异]
    D & E & F --> I[潜在陷阱]
    G & H & I --> J[迁移报告]
```

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 库映射建议 | 推荐目标语言的等价库 | ✅ |
| 语法差异分析 | 指出语法层面的主要差异 | ✅ |
| 潜在陷阱警告 | 提醒迁移中容易犯的错误 | ✅ |
| 难度评估 | 评估迁移难度等级 | ✅ |
| 迁移建议 | 提供具体的迁移步骤建议 | ✅ |

### 2.3 支持的迁移路径

| 源语言 | 目标语言 | 支持程度 |
|--------|----------|----------|
| Python | Go | ⭐⭐⭐⭐⭐ 完善 |
| JavaScript | Go | ⭐⭐⭐⭐ 较好 |
| Java | Go | ⭐⭐⭐ 基础 |
| Rust | Go | 🚧 规划中 |
| C/C++ | Go | 🚧 规划中 |

---

## 三、技术提取模块 (Extractor)

### 3.1 功能描述

从项目分析结果中提取核心技术点，生成学习路径和时间估计。

### 3.2 功能列表

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 技术点提取 | 识别项目使用的核心技术 | ✅ |
| 难度评估 | 评估每个技术点的学习难度 | ✅ |
| 时间估计 | 估计学习每个技术点所需时间 | ✅ |
| 学习路径规划 | 生成推荐的学习顺序 | ✅ |
| 分类组织 | 按类别组织技术点 | ✅ |

### 3.3 技术分类

```mermaid
graph LR
    A[技术点] --> B[核心技术]
    A --> C[进阶技术]
    A --> D[可选技术]

    B --> B1[必须掌握]
    C --> C1[推荐学习]
    D --> D1[按需了解]
```

---

## 四、Demo 学习模块 (Demo)

### 4.1 功能描述

提供分步骤的交互式 Demo 教程，支持进度追踪和技术点解锁。

### 4.2 功能列表

```mermaid
stateDiagram-v2
    [*] --> 列表查看: demo list
    列表查看 --> 开始Demo: demo start
    开始Demo --> 学习步骤
    学习步骤 --> 下一步: next
    学习步骤 --> 上一步: prev
    下一步 --> 学习步骤
    上一步 --> 学习步骤
    下一步 --> 完成Demo: 最后一步
    完成Demo --> 解锁技术点
    解锁技术点 --> 触发成就
    触发成就 --> [*]
```

| 功能点 | 描述 | 命令 | 实现状态 |
|--------|------|------|----------|
| 列出 Demo | 显示所有可用 Demo | `demo list` | ✅ |
| 开始 Demo | 开始指定 Demo | `demo start <id>` | ✅ |
| 查看进度 | 显示学习进度统计 | `demo status` | ✅ |
| 步骤导航 | 前进/后退步骤 | 交互式 | ✅ |
| 进度保存 | 自动保存学习进度 | 自动 | ✅ |
| 前置检查 | 检查 Demo 前置条件 | 自动 | ✅ |
| 技术解锁 | 完成 Demo 解锁技术点 | 自动 | ✅ |

### 4.3 内置 Demo 列表

#### 容器技术
| Demo ID | 名称 | 难度 | 时间 | 状态 |
|---------|------|------|------|------|
| linux-namespace | Linux Namespace 进程隔离 | ⭐⭐⭐ | 30min | ✅ |
| linux-cgroup | Linux Cgroups 资源限制 | ⭐⭐⭐ | 25min | ✅ |
| overlay-filesystem | OverlayFS 分层文件系统 | ⭐⭐⭐⭐ | 35min | ✅ |

#### Web 框架
| Demo ID | 名称 | 难度 | 时间 | 状态 |
|---------|------|------|------|------|
| http-router | HTTP 路由器 | ⭐⭐ | 25min | ✅ |
| middleware-chain | 中间件链 | ⭐⭐ | 20min | ✅ |
| context-object | 上下文对象 | ⭐⭐ | 15min | ✅ |

#### CLI 工具
| Demo ID | 名称 | 难度 | 时间 | 状态 |
|---------|------|------|------|------|
| command-parsing | 命令解析 | ⭐⭐ | 20min | ✅ |
| flag-handling | 标志处理 | ⭐⭐ | 15min | ✅ |

---

## 五、脚手架生成模块 (Generator)

### 5.1 功能描述

基于模板生成项目脚手架代码，支持自定义配置。

### 5.2 功能列表

```mermaid
graph TB
    A[选择模板] --> B[配置项目]
    B --> C[解析模板]
    C --> D[生成文件]
    D --> E[后处理]
    E --> F[输出结果]

    B --> B1[项目名称]
    B --> B2[输出目录]
    B --> B3[目标语言]

    E --> E1[格式化代码]
    E --> E2[初始化 Git]
```

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 模板列表 | 列出所有可用模板 | ✅ |
| 项目生成 | 基于模板生成项目 | ✅ |
| 变量替换 | 支持模板变量替换 | ✅ |
| 文件生成 | 生成完整项目结构 | ✅ |
| 后续步骤 | 提供后续操作指南 | ✅ |

### 5.3 可用模板

| 模板 ID | 名称 | 描述 | 需要技术 |
|---------|------|------|----------|
| mini-docker | Mini Docker | 简化版容器运行时 | namespace, cgroup |
| mini-gin | Mini Gin | 简化版 Web 框架 | router, middleware |
| mini-cli | Mini CLI | 简化版 CLI 框架 | command, flag |

---

## 六、交互向导模块 (Wizard)

### 6.1 功能描述

提供引导式的交互流程，帮助用户完成复杂操作。

### 6.2 功能列表

```mermaid
graph TD
    A[启动向导] --> B{选择操作}
    B -->|分析项目| C[分析流程]
    B -->|生成项目| D[生成流程]
    B -->|学习Demo| E[学习流程]

    C --> C1[输入路径]
    C1 --> C2[选择语言]
    C2 --> C3[执行分析]

    D --> D1[选择模板]
    D1 --> D2[输入名称]
    D2 --> D3[生成项目]
```

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 主向导 | 主菜单引导 | ✅ |
| 分析向导 | 项目分析引导 | ✅ |
| 生成向导 | 项目生成引导 | ✅ |
| 输入验证 | 用户输入验证 | ✅ |
| 确认提示 | 操作确认对话 | ✅ |
| 多选支持 | 多选项选择 | ✅ |

---

## 七、成就系统模块 (Achievement)

### 7.1 功能描述

游戏化的成就系统，激励用户持续学习。

### 7.2 功能列表

```mermaid
graph LR
    A[用户操作] --> B{事件类型}
    B -->|完成Demo| C[检查Demo成就]
    B -->|分析项目| D[检查分析成就]
    B -->|生成项目| E[检查生成成就]
    B -->|每日登录| F[检查连续成就]

    C & D & E & F --> G[解锁成就]
    G --> H[增加点数]
    H --> I[保存进度]
```

| 功能点 | 描述 | 命令 | 实现状态 |
|--------|------|------|----------|
| 查看成就 | 显示所有成就 | `achievement` | ✅ |
| 查看统计 | 显示学习统计 | `achievement stats` | ✅ |
| 成就解锁 | 自动检测并解锁 | 自动 | ✅ |
| 进度保存 | JSON 持久化存储 | 自动 | ✅ |
| 连续天数 | 追踪连续学习天数 | 自动 | ✅ |

### 7.3 成就类别

| 类别 | 图标 | 成就数量 | 示例 |
|------|------|----------|------|
| 学习成就 | 📚 | 5 | 初出茅庐、融会贯通 |
| 探索成就 | 🔍 | 5 | 代码考古学家、语言大师 |
| 精通成就 | ⭐ | 4 | 容器大师、Web 大师 |
| 坚持成就 | 🔥 | 3 | 三日打鱼、月度达人 |
| 特殊成就 | 💎 | 6 | 夜猫子、速通玩家 |

### 7.4 稀有度等级

| 稀有度 | 颜色 | 点数范围 |
|--------|------|----------|
| 普通 (Common) | ⚪ 白色 | 10-15 |
| 稀有 (Uncommon) | 🟢 绿色 | 20-30 |
| 精良 (Rare) | 🔵 蓝色 | 40-60 |
| 史诗 (Epic) | 🟣 紫色 | 75-100 |
| 传说 (Legendary) | 🟡 橙色 | 100-200 |

---

## 八、用户体验模块

### 8.1 进度显示 (Progress)

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 任务进度条 | 多步骤任务进度显示 | ✅ |
| 分析进度条 | 项目分析实时进度 | ✅ |
| Spinner 动画 | 加载状态动画 | ✅ |
| 耗时统计 | 显示操作耗时 | ✅ |

### 8.2 表格输出 (Table)

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 标准表格 | 带边框的数据表格 | ✅ |
| 紧凑表格 | 无边框简洁表格 | ✅ |
| 键值表格 | 键值对显示 | ✅ |
| 颜色支持 | ANSI 颜色渲染 | ✅ |

### 8.3 错误处理 (Errors)

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 友好提示 | 用户友好的错误消息 | ✅ |
| 建议方案 | 提供解决建议 | ✅ |
| 命令提示 | 提供修复命令 | ✅ |
| 相似匹配 | 命令拼写纠错 | ✅ |

### 8.4 版本信息 (Version)

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 版本显示 | 显示版本号 | ✅ |
| 构建信息 | 显示构建时间和 Git 提交 | ✅ |
| ASCII Logo | 项目 Logo 展示 | ✅ |

---

## 九、TUI 界面模块

### 9.1 功能描述

基于 Bubble Tea 的终端图形界面。

### 9.2 功能列表

| 功能点 | 描述 | 实现状态 |
|--------|------|----------|
| 主界面 | 主菜单和导航 | 🚧 开发中 |
| Demo 浏览 | Demo 列表和详情 | 🚧 开发中 |
| 进度面板 | 学习进度可视化 | 🚧 开发中 |
| 样式主题 | 统一的视觉风格 | 🚧 开发中 |

---

## 十、数据存储

### 10.1 存储位置

```
~/.rebuild/
├── progress.json      # Demo 学习进度
├── achievements.json  # 成就数据
└── config.json        # 用户配置 (规划中)
```

### 10.2 数据结构

```mermaid
erDiagram
    UserProgress {
        string CurrentDemo
        int CurrentStep
        array CompletedDemos
        array UnlockedTechs
        int TotalTime
    }

    UserAchievements {
        array Unlocked
        int TotalPoints
        int CurrentStreak
        datetime LastActive
        object Stats
    }

    UserProgress ||--o{ Demo : tracks
    UserAchievements ||--o{ Achievement : unlocks
```

---

## 附录：命令速查表

```bash
# 帮助
rebuild help
rebuild <command> --help

# 项目分析
rebuild analyze <path>
rebuild analyze https://github.com/user/repo

# 跨语言分析
rebuild crosslang <path> go

# 技术提取
rebuild extract <path>

# Demo 学习
rebuild demo list
rebuild demo start <id>
rebuild demo status

# 项目生成
rebuild generate list
rebuild generate <template> <name>

# 成就系统
rebuild achievement
rebuild achievement stats

# 交互向导
rebuild wizard

# TUI 界面
rebuild tui

# 版本信息
rebuild version
```
