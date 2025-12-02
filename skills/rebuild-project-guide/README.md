# Rebuild Project Guide - Claude Code Skill

通过对话学习开源项目核心技术，用 Go 从零仿写简化版。

## 快速安装

```bash
# 全局安装（所有项目可用）
cp -r skills/rebuild-project-guide ~/.claude/skills/

# 或项目级安装（仅当前项目）
mkdir -p .claude/skills
cp -r skills/rebuild-project-guide .claude/skills/
```

## 开始使用

安装后，直接与 Claude 对话即可。以下是一些示例：

### 学习开源项目

```
👤 我想学习 Docker 的核心原理

🤖 我来帮你分析 Docker 的核心技术栈...

   Docker 的核心技术包括：
   1. Linux Namespace - 进程隔离
   2. Cgroups - 资源限制
   3. OverlayFS - 分层文件系统

   建议从 Namespace 开始，我为你准备了一个 30 分钟的 Demo...
```

### 从零仿写项目

```
👤 帮我从零实现一个简化版 Gin 框架

🤖 好的！让我们用 Demo 驱动的方式来学习：

   Mini Gin 需要掌握 3 个核心技术：
   ✅ Demo 1: HTTP 路由器（前缀树实现）
   ✅ Demo 2: 中间件链（洋葱模型）
   ✅ Demo 3: Context 上下文

   准备好了吗？让我们从路由器开始...
```

### 跨语言迁移

```
👤 这个 Python Flask 项目怎么用 Go 重写？

🤖 让我分析一下迁移方案...

   Flask → Go 迁移建议：
   - flask → gin-gonic/gin
   - jinja2 → html/template
   - sqlalchemy → gorm

   需要注意：动态类型 → 静态类型的转换...
```

### 查看学习进度

```
👤 我的学习进度怎么样了？

🤖 你的学习进度：

   已完成 Demo: 3/8
   已解锁技术点: namespace, cgroup, router
   总学习时间: 2.5 小时

   🏆 成就: 首次完成、连续学习、容器入门
```

## 功能一览

| 功能 | 说明 |
|-----|------|
| 项目分析 | 自动识别项目类型、语言、核心模块 |
| Demo 学习 | 通过独立小 Demo 逐步掌握技术 |
| 跨语言支持 | Python/JS/Java → Go 迁移指导 |
| 脚手架生成 | 生成带注释的简化版项目代码 |
| 进度追踪 | 记录学习进度和成就徽章 |

## 内置项目模板

- **mini-docker** - 容器运行时（Namespace + Cgroups）
- **mini-gin** - Web 框架（路由 + 中间件）
- **mini-cli** - CLI 框架（命令解析 + 标志）
- **mini-redis** - 内存数据库（RESP 协议 + 数据结构）
- **mini-orm** - ORM 框架（SQL 构建 + 映射）
- **mini-rpc** - RPC 框架（编解码 + 网络通信）

## 支持的源语言

| 语言 | 状态 |
|-----|------|
| Python → Go | ✅ 完善 |
| JavaScript → Go | 🚧 开发中 |
| Java → Go | 📋 规划中 |

## 常见问题

**Q: Skill 没有被激活？**

尝试使用这些关键词触发：
- "学习 xxx 项目"
- "从零实现 xxx"
- "仿写 xxx"
- "重新构建 xxx"

**Q: 如何查看所有可用 Demo？**

直接问 Claude："有哪些 Demo 可以学习？"

**Q: 可以自定义学习路径吗？**

可以！告诉 Claude 你想学习的技术点，它会为你规划路径。

## 更多资源

- [功能文档](../../docs/FEATURES.md)
- [技术架构](../../docs/ARCHITECTURE.md)
- [CLI 工具使用](../../README.md)
