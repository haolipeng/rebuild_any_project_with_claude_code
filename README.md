# Rebuild - 从零学习开源项目

一个 Claude Code Skill，帮助你通过 Demo 驱动的方式学习开源项目的核心技术，并用 Go 语言从零仿写简化版。

## 特性

- **项目分析** - 自动识别项目类型、语言、依赖和核心模块
- **跨语言支持** - Python/JavaScript/Java 到 Go 的迁移指导
- **Demo 驱动学习** - 通过独立的小 Demo 逐步掌握核心技术
- **知识点选择** - 完成 Demo 后选择要组合的功能点
- **脚手架生成** - 生成带详细注释的简化版项目代码

## 安装

### 作为 Claude Code Skill

```bash
# 克隆项目
git clone https://github.com/haolipeng/rebuild_any_project_with_claude_code.git

# 复制 skill 到 Claude Code skills 目录
cp -r rebuild_any_project_with_claude_code/skills/rebuild-project-guide ~/.claude/skills/

# 或者项目级使用
cp -r rebuild_any_project_with_claude_code/skills/rebuild-project-guide .claude/skills/
```

### 作为独立 CLI 工具

```bash
# 编译
cd rebuild-any-project
go build -o rebuild ./cmd/rebuild

# 或者直接安装
go install github.com/rebuild-any-project/rebuild/cmd/rebuild@latest
```

## 使用

### 分析项目

```bash
rebuild analyze ./path/to/project

# 输出:
# 项目名称: flask
# 编程语言: python
# 项目类型: web
# 复杂度:   6/10
# ...
```

### 跨语言分析

```bash
rebuild crosslang ./flask go

# 输出:
# 从 python 迁移到 go 的难度评估: 中等 (3/5)
#
# 库映射建议:
#   flask -> gin-gonic/gin (推荐)
#   jinja2 -> html/template
#
# 潜在陷阱:
#   ⚠⚠⚠⚠ 动态类型到静态类型
#   ⚠⚠⚠ 异常处理机制变化
```

### 提取核心技术

```bash
rebuild extract ./docker

# 输出:
# 发现 4 个核心技术点
# 预计总学习时间: 130 分钟
#
# 核心技术:
#   1. Linux Namespace ⭐⭐⭐
#      进程隔离技术，让容器拥有独立的进程、网络、文件系统等空间
#      预计: 30 分钟 | 类别: core
```

### Demo 学习

```bash
# 列出所有 Demo
rebuild demo list

# 开始学习
rebuild demo start linux-namespace

# 查看进度
rebuild demo status
```

## Demo 学习流程

```
分析开源项目 (如 Docker)
         ↓
提取核心技术 + 生成独立 Demo
         ↓
┌─────────────────────────────────┐
│  📚 核心技术概览                 │
│  1. Namespace → Demo (30min)    │
│  2. Cgroups → Demo (25min)      │
│  3. OverlayFS → Demo (35min)    │
└─────────────────────────────────┘
         ↓
逐个完成 Demo，边做边学
(每步有：概念解释 + 代码 + 验证 + 思考题)
         ↓
完成 Demo → 解锁对应知识点
         ↓
选择已掌握的知识点组合
         ↓
生成定制化的 mini-docker 项目
```

## 项目结构

```
rebuild-any-project/
├── cmd/rebuild/           # CLI 入口
├── internal/
│   ├── analyzer/          # 项目分析
│   ├── crosslang/         # 跨语言支持
│   ├── extractor/         # 核心技术提取
│   ├── demo/              # Demo 学习系统
│   ├── tui/               # TUI 界面 (开发中)
│   └── generator/         # 输出生成 (开发中)
├── skills/                # Claude Code Skill
│   └── rebuild-project-guide/
│       └── SKILL.md
└── docs/
```

## 内置 Demo

### 容器技术
- `linux-namespace` - 进程隔离，用 Go 创建隔离的进程空间
- `linux-cgroup` - 资源限制 (开发中)
- `overlay-filesystem` - 分层文件系统 (开发中)

### Web 框架
- `http-router` - HTTP 路由，从零实现路由器
- `middleware-chain` - 中间件链，实现请求处理管道
- `context-object` - 上下文对象 (开发中)

### CLI 工具
- `command-parsing` - 命令解析 (开发中)

### 数据库
- `btree-index` - B+ 树索引 (开发中)
- `wal-log` - 预写日志 (开发中)

## 跨语言支持

目前支持从以下语言迁移到 Go：
- Python → Go (完善)
- JavaScript/TypeScript → Go (规划中)
- Java → Go (规划中)
- C/C++ → Go (规划中)

## 贡献

欢迎贡献新的 Demo 模板和语言映射规则！

1. Fork 项目
2. 创建分支 (`git checkout -b feature/new-demo`)
3. 提交更改 (`git commit -m 'Add new demo'`)
4. 推送分支 (`git push origin feature/new-demo`)
5. 创建 Pull Request

## License

MIT License
