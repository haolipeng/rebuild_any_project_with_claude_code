# Demo 完整目录

本文档包含所有可用 Demo 的详细信息。

## 容器技术 (Container)

### linux-namespace
- **ID**: `linux-namespace`
- **难度**: ⭐⭐⭐ (中等)
- **时间**: 30 分钟
- **前置**: 无
- **目标**: 理解 Linux Namespace 进程隔离原理，用 Go 创建隔离的进程空间

**学习内容**:
1. UTS Namespace - 主机名隔离
2. PID Namespace - 进程ID隔离
3. Mount Namespace - 文件系统隔离
4. 使用 syscall 创建新 Namespace

**验证命令**:
```bash
go run main.go
# 在新 namespace 中查看 hostname 和 PID
```

---

### linux-cgroup
- **ID**: `linux-cgroup`
- **难度**: ⭐⭐⭐ (中等)
- **时间**: 25 分钟
- **前置**: `linux-namespace`
- **目标**: 理解 Cgroups 资源限制机制

**学习内容**:
1. Cgroup v1 vs v2 区别
2. 内存限制
3. CPU 限制
4. 进程数限制

---

### overlay-filesystem
- **ID**: `overlay-filesystem`
- **难度**: ⭐⭐⭐⭐ (较难)
- **时间**: 35 分钟
- **前置**: `linux-namespace`
- **目标**: 理解 Docker 镜像分层原理

**学习内容**:
1. OverlayFS 工作原理
2. Lower/Upper/Work/Merged 目录
3. 写时复制 (Copy-on-Write)
4. 镜像层管理

---

## Web 框架 (Web)

### http-router
- **ID**: `http-router`
- **难度**: ⭐⭐ (简单)
- **时间**: 25 分钟
- **前置**: 无
- **目标**: 从零实现 HTTP 路由器

**学习内容**:
1. HTTP 请求解析
2. 路由匹配算法
3. 路径参数提取
4. RESTful 路由设计

**代码框架**:
```go
type Router struct {
    routes map[string]map[string]HandlerFunc
}

func (r *Router) Handle(method, pattern string, handler HandlerFunc)
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request)
```

---

### middleware-chain
- **ID**: `middleware-chain`
- **难度**: ⭐⭐ (简单)
- **时间**: 20 分钟
- **前置**: `http-router`
- **目标**: 实现中间件链模式

**学习内容**:
1. 中间件模式原理
2. 洋葱模型
3. 日志/认证/恢复中间件
4. 中间件组合

---

### context-object
- **ID**: `context-object`
- **难度**: ⭐⭐ (简单)
- **时间**: 15 分钟
- **前置**: `middleware-chain`
- **目标**: 实现请求上下文对象

**学习内容**:
1. 上下文设计模式
2. 请求作用域数据传递
3. 响应快捷方法
4. 类型安全的取值

---

## CLI 工具 (CLI)

### command-parsing
- **ID**: `command-parsing`
- **难度**: ⭐⭐ (简单)
- **时间**: 20 分钟
- **前置**: 无
- **目标**: 实现命令行解析器

**学习内容**:
1. 命令结构设计
2. 子命令支持
3. 帮助信息生成
4. 命令执行流程

---

### flag-handling
- **ID**: `flag-handling`
- **难度**: ⭐⭐ (简单)
- **时间**: 15 分钟
- **前置**: `command-parsing`
- **目标**: 实现标志解析

**学习内容**:
1. 短标志 vs 长标志
2. 类型转换
3. 默认值处理
4. 必选参数校验

---

## 数据库 (Database)

### btree-index
- **ID**: `btree-index`
- **难度**: ⭐⭐⭐⭐ (较难)
- **时间**: 40 分钟
- **前置**: 无
- **目标**: 实现 B+ 树索引

**学习内容**:
1. B+ 树数据结构
2. 节点分裂与合并
3. 范围查询
4. 持久化存储

---

### wal-log
- **ID**: `wal-log`
- **难度**: ⭐⭐⭐⭐ (较难)
- **时间**: 35 分钟
- **前置**: 无
- **目标**: 实现预写日志

**学习内容**:
1. WAL 原理
2. 日志格式设计
3. 崩溃恢复
4. 检查点机制

---

## 快速查找表

| ID | 类别 | 难度 | 时间 | 前置 |
|----|------|------|------|------|
| linux-namespace | Container | ⭐⭐⭐ | 30min | - |
| linux-cgroup | Container | ⭐⭐⭐ | 25min | namespace |
| overlay-filesystem | Container | ⭐⭐⭐⭐ | 35min | namespace |
| http-router | Web | ⭐⭐ | 25min | - |
| middleware-chain | Web | ⭐⭐ | 20min | router |
| context-object | Web | ⭐⭐ | 15min | middleware |
| command-parsing | CLI | ⭐⭐ | 20min | - |
| flag-handling | CLI | ⭐⭐ | 15min | parsing |
| btree-index | Database | ⭐⭐⭐⭐ | 40min | - |
| wal-log | Database | ⭐⭐⭐⭐ | 35min | - |
