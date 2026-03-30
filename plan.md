# Go 语言学习计划（前端/Node 工程师转型版）

> 目标：系统掌握 Go 语言，具备独立开发后端服务的能力
> 背景：有 JavaScript / Node.js 基础，类比学习，快速上手

---

## 阶段一：环境搭建 & 语言基础（第 1-2 周）

### Week 1：Hello Go World

| 任务 | 内容 | 类比 JS |
|------|------|---------|
| 安装 Go | brew install go，配置 GOPATH/GOROOT | 类似装 Node.js |
| 编辑器配置 | VS Code + Go 插件 (gopls) | 类似 ESLint + Prettier |
| 第一个程序 | `package main` + `func main()` | 类似 `index.js` 入口 |
| 变量声明 | `var`、`:=` 短声明 | 类似 `let` / `const` |
| 基础类型 | int、float64、string、bool | 和 JS 类似但强类型 |
| 格式化输出 | `fmt.Println`、`fmt.Printf` | 类似 `console.log` |

**实战练习：** 写一个命令行计算器

### Week 2：流程控制 & 函数

| 任务 | 内容 | 类比 JS |
|------|------|---------|
| 条件语句 | `if/else`（没有括号！） | 同 JS，但 if 后不需要 () |
| 循环 | `for`（Go 只有 for，没有 while） | 类似 for / while |
| Switch | `switch`（自动 break） | 同 JS，但不需要手动 break |
| 函数 | 多返回值、命名返回值 | 类似 JS 解构返回 |
| 错误处理 | `error` 类型，`if err != nil` | 类比 try/catch 但更显式 |
| defer | 延迟执行，类似清理操作 | 类比 finally |

**实战练习：** 文件读取工具（读取并打印文本文件内容）

---

## 阶段二：核心特性（第 3-4 周）

### Week 3：数据结构

| 任务 | 内容 | 类比 JS |
|------|------|---------|
| 数组 & 切片 | slice 动态数组，append | 类似 JS Array |
| Map | `map[string]int` | 类似 JS Object / Map |
| 结构体 struct | 自定义类型 | 类似 JS class / 对象字面量 |
| 指针 | `&` 取地址，`*` 解引用 | JS 没有指针，需重点理解 |
| 方法 | 给 struct 绑定方法 | 类比 class 的方法 |

**实战练习：** 实现一个简单的学生管理系统（增删改查 + 切片存储）

### Week 4：接口 & 包管理

| 任务 | 内容 | 类比 JS |
|------|------|---------|
| 接口 interface | 隐式实现，duck typing | 类似 TS interface，但隐式 |
| 嵌入 embedding | struct 组合复用 | 类比 class extends |
| Go Modules | `go mod init`、`go get` | 类比 npm init / npm install |
| 包的组织 | package 声明与导入 | 类比 ES Module import/export |
| 常用标准库 | fmt、os、strings、strconv | 类比 Node.js 内置模块 |

**实战练习：** 封装一个通用的 HTTP 请求工具包

---

## 阶段三：并发编程（第 5-6 周）⭐ Go 最大亮点

### Week 5：Goroutine & Channel

| 任务 | 内容 | 类比 JS |
|------|------|---------|
| Goroutine | `go func()` 轻量级线程 | 类比 async/await 但真并发 |
| Channel | goroutine 间通信管道 | 类比 EventEmitter / 消息队列 |
| select | 多路 channel 选择 | 类比 Promise.race |
| WaitGroup | 等待多个 goroutine 完成 | 类比 Promise.all |

**实战练习：** 并发爬虫（同时爬取多个 URL）

### Week 6：同步 & 最佳实践

| 任务 | 内容 |
|------|------|
| sync.Mutex | 互斥锁，防止竞态条件 |
| sync.Once | 单例模式 |
| context | 超时控制、取消信号 |
| 竞态检测 | `go run -race` |

**实战练习：** 带超时控制的并发任务调度器

---

## 阶段四：Web 开发实战（第 7-9 周）

### Week 7：标准库 HTTP & 路由

```
net/http        → 内置 HTTP 服务器（类比 Node http 模块）
Gin 框架        → 类比 Express.js（最流行的 Go Web 框架）
路由分组         → 类比 Express Router
中间件           → 类比 Express middleware
```

**实战练习：** 用 Gin 搭建一个 RESTful API（CRUD）

### Week 8：数据库操作

```
database/sql    → 标准数据库接口
GORM            → ORM 框架（类比 Sequelize / Prisma）
MySQL / PostgreSQL 连接
事务处理
```

**实战练习：** 用户注册登录接口（数据库持久化）

### Week 9：完整项目

```
JWT 鉴权         → 类比 Node.js JWT
配置文件管理      → viper（类比 dotenv）
日志系统          → zap（类比 winston）
项目结构规范      → MVC 分层
```

**实战项目：** 完整的 Todo 应用后端 API

---

## 阶段五：进阶 & 工程化（第 10-12 周）

### Week 10：测试 & 工具

```
go test         → 单元测试（类比 Jest）
testify         → 断言库（类比 Jest expect）
benchmark       → 性能基准测试
go vet / golangci-lint → 代码检查
```

### Week 11：部署 & Docker

```
go build        → 编译成单一二进制文件（比 Node 更简单！）
Dockerfile      → 多阶段构建，镜像极小
交叉编译         → 一行命令编译 Linux/Windows/Mac
```

### Week 12：微服务 & 进阶

```
gRPC            → 高性能 RPC（比 REST 更快）
go-micro / Kratos → 微服务框架
Redis 集成       → go-redis
消息队列          → kafka-go / asynq
```

---

## 学习资源推荐

### 文档 & 书籍
- [官方 Tour of Go](https://tour.golang.org) — 入门必看，交互式
- [Go by Example](https://gobyexample.com) — 代码示例驱动
- 《Go 语言圣经》（The Go Programming Language）— 最权威书籍
- 《Go 语言高级编程》— 深入原理

### 视频
- B站：《8小时转职Golang工程师》
- YouTube：TechWorld with Nana - Go Tutorial

### 刷题
- [Gophercises](https://gophercises.com) — Go 专项练习
- LeetCode（用 Go 刷题，熟悉语法）

---

## 每日学习节奏建议

```
工作日：1-1.5 小时
  - 30 min 看文档/视频
  - 30-60 min 写代码练习

周末：3-4 小时
  - 完成本周实战项目
  - 复盘总结笔记
```

---

## 关键思维转变（JS → Go）

| JS/Node 思维 | Go 思维 |
|-------------|---------|
| 动态类型，随意赋值 | 静态类型，编译期检查 |
| Promise/async 异步 | goroutine 真并发 |
| npm 包极多 | 标准库强大，能不用第三方就不用 |
| 异常用 try/catch | 错误是返回值，显式处理 |
| 原型链继承 | 组合优于继承 |
| 解释执行 | 编译成二进制，性能碾压 |

---

*计划开始时间：2026 年 3 月*
*预计完成时间：2026 年 6 月（12 周）*
