# Week 12：微服务 & 进阶 (高阶视野)

> 类比背景：恭喜你坚持到了最后！当你掌握了 Go 的语法、并发控制、Web 框架和部署之后，你已经具备了开发独立单体应用的能力。本周我们拔高视野，看看 Go 语言统治的最终领域——微服务 (Microservices) 与后端中间件。

---

## 1. gRPC 与 Protocol Buffers

> 在传统的 HTTP/JSON API 中，前端和后端、后端各个服务之间的调用都是通过发送 JSON。但在高并发的微服务集群中，JSON 的解析太慢、体积太大。于是 Google 开发了 `gRPC`。

### 核心区别：REST API vs gRPC

| 特性 | REST API (Gin写的那种) | gRPC |
|------|------------------------|------|
| 通信协议 | HTTP/1.1 | HTTP/2 (自带复用、流式传输) |
| 数据格式 | JSON (文本) | Protobuf (二进制加密包) |
| 性能 | 较慢 | **极快** (比 JSON 快 5-10 倍) |
| 接口定义 | 手写 Swagger/文档 | 强制写 `.proto` 接口定义文件并**自动生成代码** |

### Protobuf 长什么样？
通常我们编写一个 `.proto` 文件，描述接口和数据结构。
```protobuf
syntax = "proto3";
package hello;

// 定义请求与返回的结构
message HelloRequest {
  string name = 1;
}

message HelloReply {
  string message = 1;
}

// 定义服务 (接口)
service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply) {}
}
```
然后用命令行工具（protoc）一键生成 Go 的代码供项目直接调用。Go 和 gRPC 是天生的绝配。

---

## 2. 缓存：Redis 集成

> 无论是单体还是微服务，Redis 都是最关键的组件之一。Go 中最主流的 Redis 客户端是 `go-redis`。

```bash
go get github.com/redis/go-redis/v9
```

```go
import (
    "context"
    "fmt"
    "time"
    "github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func main() {
    // 1. 初始化客户端
    rdb := redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "", // 密码
        DB:       0,  // 数据库序号
    })

    // 2. 存数据 (并设置过期时间为 1 分钟)
    err := rdb.Set(ctx, "username", "jack", time.Minute).Err()
    if err != nil {
        panic(err)
    }

    // 3. 取数据
    val, err := rdb.Get(ctx, "username").Result()
    if err == redis.Nil {
        fmt.Println("键不存在")
    } else if err != nil {
        panic(err)
    } else {
        fmt.Println("获取到的值:", val)
    }
}
```

---

## 3. 消息队列：Kafka / RabbitMQ / Asynq

> 在微服务架构中，服务之间往往不直接调用，而是通过消息队列进行“异步解耦”。

- **Kafka** (`github.com/segmentio/kafka-go`)：适合超大数据量的日志、点击流传输。
- **RabbitMQ**：适合订单处理、支付回调等可靠性要求极高的场景。
- **Asynq** (`github.com/hibiken/asynq`)：Go 社区非常有名的基于 Redis 的轻量级异步任务队列。（类比 Node.js 中的 `BullMQ`）。如果你不想引入沉重的 Kafka，Asynq 是完美选择。

---

## 🎉 课程结语：你的全栈工程师进阶之路

从第一周对 `func main()` 和类型的困惑，到指针与结构体，再到并发机制 `Goroutine` 与 `Channel`，最后搭建了属于自己的 HTTP 接口、连接了数据库，甚至学会了 Docker 部署打包。

Go 语言的学习曲线是：**前期被类型和错误处理折磨，后期越写越爽，因为性能优越、并发简单，且不需要配置任何底层环境。**

接下来你该做什么？
1. **重构项目**：选一个你以前用 Node.js/JavaScript 写的项目，尝试用 Gin + GORM + Viper 把它彻底重写一遍。
2. **刷开源**：去 GitHub 上看一看知名开源项目（如 Kubernetes, Docker, Gitea）的代码结构。
3. **享受 Go！** 享受一键编译、毫秒级响应、没有 node_modules 的清爽世界吧！

> *祝你 Gopher 之路顺利！*
