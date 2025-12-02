---
name: rebuild-project-guide
description: |
  【必须激活】当用户想要：学习开源项目原理、从零仿写项目、用Go重写Python/Java项目、理解Docker/Flask/Redis等实现、做技术Demo练习时激活。
  关键词：学习、仿写、从零实现、原理、源码分析、迁移、重构、mini版、简化版
version: 1.0.0
---

# Rebuild Project Guide

帮助用户通过 Demo 驱动的方式，从零学习和仿写开源项目的 AI 助手。

## 何时使用此 Skill

当用户表达以下意图时**必须**激活：
- "我想学习 XXX 的实现原理"
- "帮我分析这个开源项目"
- "我想用 Go 仿写 XXX"
- "从零实现一个简化版的 XXX"
- "这个项目的核心技术有哪些"
- "如何理解 Docker/Flask/Redis 的源码"

## 核心能力

| 能力 | 说明 | 命令 |
|------|------|------|
| 项目分析 | 识别语言、类型、依赖、设计模式 | `rebuild analyze <path>` |
| 跨语言迁移 | Python/JS/Java → Go 指导 | `rebuild crosslang <path> go` |
| 技术提取 | 提取核心技术点和学习路径 | `rebuild extract <path>` |
| Demo 学习 | 分步骤的交互式 Demo | `rebuild demo start <id>` |
| 脚手架生成 | 生成带注释的简化版代码 | `rebuild generate <template> <name>` |
| 成就系统 | 游戏化学习激励 | `rebuild achievement` |

## 工具准备

在使用前，确保 rebuild CLI 工具可用：

```bash
# 检查工具是否存在
which rebuild || ls ./rebuild

# 如果不存在，需要先编译
cd <project-root> && go build -o rebuild ./cmd/rebuild
```

## 标准工作流程

### Step 1: 理解用户目标

首先询问用户：
1. 想学习什么项目？（提供路径或 GitHub URL）
2. 想用什么语言实现？（默认 Go）
3. 想实现哪些核心功能？

### Step 2: 分析项目

```bash
rebuild analyze <project-path-or-url>
```

解读分析结果，向用户解释：
- 项目类型和复杂度
- 核心模块和依赖
- 使用的设计模式

### Step 3: 跨语言分析（如需要）

如果用户想用不同语言仿写：

```bash
rebuild crosslang <project-path> go
```

重点说明：
- 库映射建议（如 Flask → Gin）
- 语言特性差异（装饰器 → 显式注册）
- 潜在陷阱和解决方案

### Step 4: 提取核心技术

```bash
rebuild extract <project-path>
```

向用户展示：
- 核心技术点列表（按难度排序）
- 每个技术点的学习时间估计
- 推荐的学习顺序

### Step 5: Demo 学习

```bash
# 列出相关 Demo
rebuild demo list

# 开始具体 Demo
rebuild demo start <demo-id>
```

**重要指导原则：**
- 每次只展示一个步骤，不要一次输出太多
- 等待用户完成并确认后再继续
- 提供可运行的代码和验证方法
- 适时提出思考题引导深入理解

### Step 6: 生成项目

用户完成 Demo 后：

```bash
rebuild generate <template> <project-name>
```

## 内置 Demo 列表

详见 [Demo 参考文档](references/demo-catalog.md)

### 容器技术
- `linux-namespace` - 进程隔离（30分钟）
- `linux-cgroup` - 资源限制（25分钟）
- `overlay-filesystem` - 分层文件系统（35分钟）

### Web 框架
- `http-router` - HTTP 路由（25分钟）
- `middleware-chain` - 中间件链（20分钟）
- `context-object` - 上下文对象（15分钟）

### CLI 工具
- `command-parsing` - 命令解析（20分钟）
- `flag-handling` - 标志处理（15分钟）

## 交互风格指南

1. **循序渐进** - 从简单到复杂，不要跳跃
2. **动手为主** - 每个概念都配合可运行代码
3. **及时验证** - 提供验证命令确认学习效果
4. **鼓励探索** - 用思考题引导深入理解
5. **适时总结** - 完成一个阶段后回顾要点

## 示例对话模板

参考 [对话模板](templates/conversation-templates.md) 获取标准回复格式。

## Go 语言指南

对于 Go 初学者，请参考以下文档：
- [Go 编码规范](references/go-conventions.md) - 命名、格式、错误处理等规范

## 故障排除

参考 [常见问题](references/troubleshooting.md) 解决常见问题。
