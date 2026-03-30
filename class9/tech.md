# Week 9：完整项目构建与生态

> 类比背景：在 Node.js 写企业级后端时，我们会用到 `dotenv` 来管理配置，用 `winston` 打日志，用 `jsonwebtoken` 做鉴权。本周我们将学习 Go 语言中最对应的顶级生态库，并梳理如何组织一个标准的 Web 项目结构。

---

## 1. 配置文件管理：Viper

> `viper` 是 Go 中最流行的配置管理库，支持 JSON/YAML/TOML，甚至可以监听配置文件热重载。

### 安装与使用
```bash
go get -u github.com/spf13/viper
```

```go
import "github.com/spf13/viper"

func InitConfig() {
    viper.SetConfigName("config") // 配置文件名称 (不带扩展名)
    viper.SetConfigType("yaml")   // 配置文件类型
    viper.AddConfigPath(".")      // 查找路径（当前目录）
    
    if err := viper.ReadInConfig(); err != nil {
        panic(fmt.Errorf("致命错误，读取配置失败: %w", err))
    }
    
    // 读取配置
    port := viper.GetInt("server.port")
    dbHost := viper.GetString("database.host")
    fmt.Println("Server running on port:", port)
}
```

---

## 2. 日志系统：Zap

> `zap` 是 Uber 开源的超高性能日志库。比标准库 `log` 快很多倍，且支持结构化日志（JSON 格式）。

### 安装与使用
```bash
go get -u go.uber.org/zap
```

```go
import "go.uber.org/zap"

func main() {
    // 生产环境推荐 NewProduction (JSON输出)，开发环境推荐 NewDevelopment (控制台输出)
    logger, _ := zap.NewProduction()
    defer logger.Sync() // 刷盘，确保日志全写进磁盘
    
    // 强类型的日志输出，性能极高
    logger.Info("请求成功",
        zap.String("url", "/api/v1/users"),
        zap.Int("status", 200),
        zap.Duration("cost", time.Millisecond*50),
    )
}
```

---

## 3. JWT 鉴权

> JWT (JSON Web Token) 是目前前后端分离项目中最主流的鉴权方式。在 Go 中最常用的库是 `golang-jwt/jwt`。

### 安装与使用
```bash
go get -u github.com/golang-jwt/jwt/v5
```

```go
import "github.com/golang-jwt/jwt/v5"

var secretKey = []byte("super_secret_key")

// 签发 Token
func GenerateToken(userID int) (string, error) {
    claims := jwt.MapClaims{
        "user_id": userID,
        "exp":     time.Now().Add(time.Hour * 24).Unix(), // 过期时间
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secretKey)
}

// 解析 Token
func ParseToken(tokenStr string) (jwt.MapClaims, error) {
    token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        return secretKey, nil
    })
    
    if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
        return claims, nil
    } else {
        return nil, err
    }
}
```

---

## 4. 标准工程目录结构 (MVC / 分层架构)

> 虽然 Go 官方没有强制规定目录结构，但社区一般遵循 `Standard Go Project Layout`。在 Web API 开发中，通常分这几层：

```text
my-project/
├── config/         # 配置文件 (config.yaml) 及 viper 解析代码
├── controllers/    # 控制器层 (处理 HTTP 路由、参数绑定，调用 Service)
├── models/         # 数据模型层 (定义 GORM struct 实体)
├── routes/         # 路由层 (定义 Gin 路由注册)
├── services/       # 业务逻辑层 (核心代码，写业务逻辑)
├── pkg/            # 公共工具包 (如 JWT、日志配置等)
├── main.go         # 入口文件
├── go.mod          # 依赖管理
```

---

## 💡 课后综合大题：组装完整 Todo 应用核心组件

> 🎯 **目的**：体会一个稍微复杂的模块如何运用 `Zap` 打日志、运用 `JWT` 生成 token 并在 `Gin` 路由中进行拦截保护。

**题目要求（只需编写核心逻辑即可，不要求运行通）：**

1. 编写一个中间件 `JWTAuthMiddleware()`：
   - 从 HTTP 请求头的 `Authorization` 字段获取 Token（假设格式为 `Bearer <token>`）。
   - 解析 Token。如果无效，使用 `gin.Context` 返回 401 错误，并打印一条 `zap` 错误日志。
   - 如果有效，通过 `c.Set("user_id", userID)` 将解析出的用户 ID 存入上下文，并 `c.Next()` 放行。
2. 在 `main` 中配置一段 Gin 路由：
   - 包含一个不需要鉴权的 `/login` 接口，它内部调用 `GenerateToken`，并通过 JSON 返回给客户端。
   - 包含一个受 `JWTAuthMiddleware` 保护的路由组 `/api`，其下有一个 `/todos` 接口，获取数据时顺便记录一条 `zap.Info` 成功访问的日志。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

var secretKey = []byte("super_secret_key")
var logger *zap.Logger

// 初始化日志
func init() {
	logger, _ = zap.NewDevelopment()
}

// 签发 Token
func GenerateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// 解析 Token
func ParseToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}

// 1. JWT 鉴权中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供 Token"})
			c.Abort()
			return
		}

		// 按空格分割 "Bearer xxxxx"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 格式错误"})
			c.Abort()
			return
		}

		claims, err := ParseToken(parts[1])
		if err != nil {
			logger.Error("Token 验证失败", zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 Token"})
			c.Abort()
			return
		}

		// 解析成功，将 user_id 保存到上下文中供后续接口使用
		c.Set("user_id", claims["user_id"])
		c.Next()
	}
}

// 2. 路由组装
func main() {
	defer logger.Sync()

	r := gin.Default()

	// 开放接口：登录
	r.POST("/login", func(c *gin.Context) {
		// 假装校验密码成功，获取了 userID = 1
		token, err := GenerateToken(1)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "生成 Token 失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token})
	})

	// 受保护的 API 组
	api := r.Group("/api", JWTAuthMiddleware())
	{
		api.GET("/todos", func(c *gin.Context) {
			userID, _ := c.Get("user_id") // 从上下文中提取 user_id
			
			// 记录一条结构化的请求日志
			logger.Info("用户访问待办列表", 
				zap.Any("userID", userID),
				zap.String("path", c.Request.URL.Path),
			)

			c.JSON(http.StatusOK, gin.H{
				"msg": fmt.Sprintf("这是用户 %v 的代办事项", userID),
			})
		})
	}

	r.Run(":8080")
}
```

</details>