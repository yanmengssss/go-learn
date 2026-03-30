# Week 7：标准库 HTTP & 路由 (Web 开发起步)

> 类比背景：在 Node.js 中搭建 Web 服务器，通常会立刻想到 `Express.js` 或者 `Koa`，因为原生的 `http` 模块不太好用。而在 Go 语言中，自带的 `net/http` 标准库已经非常强大了。本周我们将学习原生的 Web 开发，以及 Go 最火的 Web 框架：**Gin**。

---

## 1. 原生 `net/http` 标准库

> Go 自带了一个强大的并发 HTTP 服务器，每一个请求都会被自动分配在一个独立的 `Goroutine` 中处理！

### 最简单的 Web Server
```go
package main

import (
    "fmt"
    "net/http"
)

// 处理函数 (Handler)
// 类比 Express 的 (req, res) => {}
// http.ResponseWriter 用来返回数据，*http.Request 包含了请求的所有信息
func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, Go Web! 你请求的路径是: %s", r.URL.Path)
}

func main() {
    // 绑定路由与处理函数
    http.HandleFunc("/", helloHandler)

    // 启动服务器
    fmt.Println("服务器启动在 http://localhost:8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
        panic(err)
    }
}
```

---

## 2. Gin 框架简介

> 为什么用框架？原生的 `net/http` 缺乏好用的路由参数解析（如 `/user/:id`）、中间件管理和 JSON 数据绑定。
> **Gin** 是 Go 中最流行的 Web 框架（在 GitHub 拥有 70k+ Stars），它的 API 设计非常接近 `Express.js`。

### 安装 Gin
打开终端，在你的项目目录下运行（前提是你已经 `go mod init` 了）：
```bash
go get -u github.com/gin-gonic/gin
```

### Gin 基础示例
```go
import "github.com/gin-gonic/gin"

func main() {
    // 1. 创建一个默认的路由引擎（包含了日志和恢复中间件）
    r := gin.Default()

    // 2. 绑定 GET 请求路由
    r.GET("/ping", func(c *gin.Context) {
        // c.JSON 自动将 map 或 struct 序列化为 JSON 字符串
        c.JSON(200, gin.H{
            "message": "pong",
            "status":  "success",
        })
    })

    // 3. 启动服务 (默认跑在 0.0.0.0:8080)
    r.Run() 
}
```

---

## 3. 路由与参数解析 (Gin)

### 路径参数 (Path Params)
```go
// 请求 /user/john
r.GET("/user/:name", func(c *gin.Context) {
    name := c.Param("name") // 获取 URL 里的 name
    c.String(200, "Hello %s", name)
})
```

### 查询参数 (Query Params)
```go
// 请求 /search?keyword=golang&page=1
r.GET("/search", func(c *gin.Context) {
    keyword := c.Query("keyword") // 如果没有该参数则为空字符串 ""
    page := c.DefaultQuery("page", "1") // 可以设置默认值
    
    c.JSON(200, gin.H{"keyword": keyword, "page": page})
})
```

### JSON 请求体解析 (Body Binding) ⭐
> Gin 提供了强大的 Bind 特性，可以将前端传来的 JSON 自动赋值给 Go 的结构体。

```go
type LoginReq struct {
    Username string `json:"user" binding:"required"` // binding 用来做参数校验
    Password string `json:"pwd" binding:"required"`
}

r.POST("/login", func(c *gin.Context) {
    var req LoginReq
    // 将 request body 里的 json 解析到 req 结构体
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "参数错误 " + err.Error()})
        return
    }
    
    // 登录逻辑...
    c.JSON(200, gin.H{"message": "登录成功", "user": req.Username})
})
```

---

## 4. 路由分组与中间件

> 类比 Express.js 中的 `app.use()` 和 `express.Router()`。

```go
// 1. 定义一个简单的鉴权中间件
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token != "123456" {
            c.JSON(401, gin.H{"error": "未授权"})
            c.Abort() // 阻断请求，不执行后面的 handler
            return
        }
        c.Next() // 放行，继续执行后续逻辑
    }
}

func main() {
    r := gin.Default()

    // 2. 创建路由组，并应用中间件
    api := r.Group("/api", AuthMiddleware())
    {
        api.GET("/profile", func(c *gin.Context) {
            c.JSON(200, gin.H{"msg": "这是加密的个人信息"})
        })
        api.POST("/settings", func(c *gin.Context) { ... })
    }
    
    r.Run()
}
```

---

## 💡 课后综合大题：RESTful Todo API

> 🎯 **目的**：结合 Gin 框架，手写一个满足 RESTful 风格的增删改查内存 API。

**题目要求：**

使用 `Gin` 框架实现以下接口。不用连数据库，在代码里定义一个全局的 `[]Todo` 切片即可（需要注意：全局切片可能存在并发读写问题，进阶的话可以加上互斥锁 `sync.Mutex`）。

结构体定义：
```go
type Todo struct {
    ID     int    `json:"id"`
    Title  string `json:"title" binding:"required"`
    Status bool   `json:"status"` // false为未完成，true为已完成
}
```

接口列表：
1. **GET `/todos`**：返回所有的 todos 列表。
2. **POST `/todos`**：接收 JSON 创建一个新的 todo。ID 由后端自增生成，Status 默认设为 false。
3. **PUT `/todos/:id`**：接收 JSON 修改对应的 title 和 status。
4. **DELETE `/todos/:id`**：根据 ID 删除。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

type Todo struct {
	ID     int    `json:"id"`
	Title  string `json:"title" binding:"required"`
	Status bool   `json:"status"`
}

// 模拟数据库
var (
	todos  = make([]Todo, 0)
	nextID = 1
	mu     sync.Mutex // 因为 http 是并发处理的，对 slice 读写必须加锁
)

func main() {
	r := gin.Default()

	r.GET("/todos", getTodos)
	r.POST("/todos", createTodo)
	r.PUT("/todos/:id", updateTodo)
	r.DELETE("/todos/:id", deleteTodo)

	r.Run(":8080")
}

func getTodos(c *gin.Context) {
	mu.Lock()
	defer mu.Unlock()
	c.JSON(http.StatusOK, gin.H{"data": todos})
}

func createTodo(c *gin.Context) {
	var req Todo
	// 校验参数
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	mu.Lock()
	req.ID = nextID
	nextID++
	req.Status = false // 默认未完成
	todos = append(todos, req)
	mu.Unlock()

	c.JSON(http.StatusOK, gin.H{"data": req})
}

func updateTodo(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID 格式错误"})
		return
	}

	var req Todo
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i, t := range todos {
		if t.ID == id {
			todos[i].Title = req.Title
			todos[i].Status = req.Status
			c.JSON(http.StatusOK, gin.H{"data": todos[i]})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "未找到对应的 Todo"})
}

func deleteTodo(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID 格式错误"})
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i, t := range todos {
		if t.ID == id {
			// 从切片中删除
			todos = append(todos[:i], todos[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "未找到对应的 Todo"})
}
```

</details>