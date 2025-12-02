# 跨语言库映射参考

## Python → Go

### Web 框架

| Python | Go | 说明 |
|--------|-----|------|
| Flask | gin-gonic/gin | 轻量级 Web 框架，API 相似 |
| Django | - | 无直接对应，通常组合多个库 |
| FastAPI | fiber/v2 | 高性能，支持 OpenAPI |
| Requests | net/http | 标准库即可 |
| aiohttp | net/http | Go 原生支持并发 |

### 数据处理

| Python | Go | 说明 |
|--------|-----|------|
| Pandas | gonum/dataframe | 数据分析 |
| NumPy | gonum/mat | 矩阵运算 |
| JSON | encoding/json | 标准库 |
| YAML | gopkg.in/yaml.v3 | 常用第三方库 |

### 数据库

| Python | Go | 说明 |
|--------|-----|------|
| SQLAlchemy | gorm.io/gorm | ORM 框架 |
| psycopg2 | lib/pq | PostgreSQL 驱动 |
| redis-py | go-redis/redis | Redis 客户端 |
| pymongo | mongo-driver | MongoDB 驱动 |

### CLI

| Python | Go | 说明 |
|--------|-----|------|
| Click | spf13/cobra | 命令行框架 |
| argparse | flag | 标准库 |
| Rich | charmbracelet/lipgloss | 终端美化 |

### 测试

| Python | Go | 说明 |
|--------|-----|------|
| pytest | testing | 标准库 |
| mock | testify/mock | 常用第三方库 |
| coverage | go test -cover | 内置支持 |

---

## JavaScript/TypeScript → Go

### Web 框架

| JS/TS | Go | 说明 |
|-------|-----|------|
| Express | gin-gonic/gin | API 设计相似 |
| Koa | echo | 中间件模式 |
| NestJS | go-micro | 微服务框架 |
| Fastify | fiber | 高性能 |

### 实用工具

| JS/TS | Go | 说明 |
|-------|-----|------|
| Lodash | samber/lo | 泛型工具库 |
| Axios | resty | HTTP 客户端 |
| Moment.js | time | 标准库 |
| Winston | zerolog | 日志库 |

### 数据库

| JS/TS | Go | 说明 |
|-------|-----|------|
| Prisma | ent | 类型安全 ORM |
| TypeORM | gorm | 通用 ORM |
| Mongoose | mongo-driver | MongoDB |
| ioredis | go-redis | Redis |

---

## Java → Go

### Web 框架

| Java | Go | 说明 |
|------|-----|------|
| Spring Boot | go-micro + gin | 需要组合多个库 |
| Spring MVC | gin | Web 层 |
| Jersey | gorilla/mux | REST API |

### 数据层

| Java | Go | 说明 |
|------|-----|------|
| Hibernate | gorm | ORM |
| MyBatis | sqlx | SQL 映射 |
| JPA | ent | 类型安全 |

### 并发

| Java | Go | 说明 |
|------|-----|------|
| ExecutorService | goroutine | 原生支持 |
| CompletableFuture | channel | CSP 模型 |
| synchronized | sync.Mutex | 互斥锁 |

---

## 语言特性映射

### 错误处理

| 语言 | 方式 | Go 对应 |
|------|------|---------|
| Python | try/except | if err != nil |
| Java | try/catch | if err != nil |
| JS/TS | try/catch + Promise | if err != nil |

### 并发模型

| 语言 | 模型 | Go 对应 |
|------|------|---------|
| Python | asyncio/threading | goroutine |
| Java | Thread/ExecutorService | goroutine |
| JS/TS | Promise/async-await | goroutine + channel |

### 面向对象

| 概念 | Python/Java/TS | Go |
|------|----------------|-----|
| 类 | class | struct + 方法 |
| 继承 | extends | 组合 |
| 接口 | interface | interface (隐式实现) |
| 装饰器 | @decorator | 显式包装函数 |

---

## 常见陷阱

### 1. 空值处理

**Python**: `None`
**Java**: `null`
**Go**: 零值 + 指针

```go
// Go 中避免 nil 指针
if ptr != nil {
    // 使用 *ptr
}
```

### 2. 错误传播

**Python/Java**: 异常会自动传播
**Go**: 必须显式处理每个错误

```go
result, err := doSomething()
if err != nil {
    return fmt.Errorf("context: %w", err)
}
```

### 3. 泛型

**Python**: 动态类型，无需泛型
**Java**: 类型擦除泛型
**Go 1.18+**: 真正的泛型支持

```go
func Map[T, U any](slice []T, fn func(T) U) []U {
    // ...
}
```

### 4. 包管理

| 语言 | 工具 | Go 对应 |
|------|------|---------|
| Python | pip/poetry | go mod |
| Java | Maven/Gradle | go mod |
| JS/TS | npm/yarn | go mod |
