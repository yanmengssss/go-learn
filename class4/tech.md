# Week 4：接口 & 包管理

> 类比背景：有 JavaScript / Node.js 基础。本周将学习 Go 中实现多态的利器（接口）、代码复用（嵌入）、以及项目工程化管理（Go Modules）。

---

## 1. 接口 (Interface)

> Go 的接口是**隐式实现**的（Duck Typing：如果它走起来像鸭子，叫起来像鸭子，那它就是鸭子）。不需要像 TS/Java 那样写 `implements`。

### 定义与实现
```go
// 1. 定义接口
type Notifier interface {
    Send(msg string) error
}

// 2. 定义结构体
type EmailNotifier struct {
    EmailAddress string
}

// 3. 实现接口方法（只要方法签名一致，就自动实现了该接口！）
func (e *EmailNotifier) Send(msg string) error {
    fmt.Printf("发送邮件到 %s: %s\n", e.EmailAddress, msg)
    return nil
}

type SMSNotifier struct {
    PhoneNumber string
}

func (s *SMSNotifier) Send(msg string) error {
    fmt.Printf("发送短信到 %s: %s\n", s.PhoneNumber, msg)
    return nil
}

// 4. 使用接口作为参数，实现多态
func NotifyUser(n Notifier, msg string) {
    n.Send(msg)
}

func main() {
    email := &EmailNotifier{EmailAddress: "test@example.com"}
    sms := &SMSNotifier{PhoneNumber: "13800138000"}

    NotifyUser(email, "欢迎注册！")
    NotifyUser(sms, "您的验证码是 1234")
}
```

### 空接口 `any` (或 `interface{}`)
代表任意类型，类比 TS 的 `any`。
```go
func printAnything(val any) { // Go 1.18 之前写成 interface{}
    fmt.Println(val)
}
```

---

## 2. 嵌入 (Embedding) - 组合复用

> Go 没有 `extends` 继承，它提倡**组合 (Composition)**。通过结构体嵌入实现类似继承的效果。

```go
type BaseService struct {
    Host string
}

func (b *BaseService) Log(msg string) {
    fmt.Println("[LOG]", msg)
}

type UserService struct {
    BaseService // 匿名嵌入
    Token string
}

func main() {
    u := UserService{
        BaseService: BaseService{Host: "api.example.com"},
        Token: "abc",
    }
    // 直接调用嵌入结构体的方法和属性！
    fmt.Println(u.Host) 
    u.Log("User login") 
}
```

---

## 3. Go Modules & 包管理

> 类比 Node.js 的 `npm` 和 `package.json`。

### 核心命令
- `go mod init <module-name>`：初始化项目（类比 `npm init`），生成 `go.mod` 文件。
- `go get <package>`：下载依赖（类比 `npm install`），更新 `go.mod` 和 `go.sum`。
- `go mod tidy`：清理无用依赖，补全缺失依赖。

### 包的组织 (Package)
- Go 以**文件夹**为单位划分包。同一个文件夹下的所有文件必须属于同一个 `package`。
- **首字母大写**的变量/函数/结构体是**公开的 (Exported)**，可以在包外访问（类比 `export`）。
- **首字母小写**是**私有的 (Unexported)**，只能在包内使用。

---

## 4. 常用标准库

> Go 的标准库非常强大，很多时候不需要第三方包（类比 Node.js 内置模块）。

- `fmt`：格式化输入输出。
- `os`：操作系统交互（读写文件、环境变量）。
- `strings`：字符串操作（拼接、切割、替换）。
- `strconv`：字符串与基础类型转换（如字符串转数字 `strconv.Atoi`）。
- `net/http`：HTTP 客户端与服务端。
- `encoding/json`：JSON 序列化与反序列化。

---

## 💡 课后综合大题：通用 HTTP 请求工具包

> 🎯 **目的**：结合**接口、空接口、结构体嵌入、标准库(net/http, encoding/json)**，封装一个简单的 HTTP 客户端工具。

**题目要求：**

1. 定义一个接口 `HTTPClient`，包含一个方法 `Get(url string, result any) error`。
   - `result any` 用于接收 JSON 解析后的结构体指针。
2. 定义一个基础结构体 `BaseClient`，包含字段 `Timeout` (int，表示超时秒数)。
3. 定义一个结构体 `MyClient`，**嵌入** `BaseClient`，并实现 `HTTPClient` 接口的 `Get` 方法。
   - 在 `Get` 方法中，使用标准库 `net/http` 发起 GET 请求：`resp, err := http.Get(url)`。
   - 记得 `defer resp.Body.Close()`。
   - 使用标准库 `encoding/json` 解析响应体：`json.NewDecoder(resp.Body).Decode(result)`。
4. 在 `main` 函数中：
   - 定义一个结构体 `Todo` 用于接收数据：`type Todo struct { UserID int; ID int; Title string; Completed bool }`。
   - 实例化 `MyClient`。
   - 调用 `Get` 方法请求 `https://jsonplaceholder.typicode.com/todos/1`。
   - 打印解析后的 `Todo` 结构体数据。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// 1. 定义接口
type HTTPClient interface {
	Get(url string, result any) error
}

// 2. 基础结构体
type BaseClient struct {
	Timeout int
}

// 3. 具体客户端，嵌入 BaseClient
type MyClient struct {
	BaseClient
}

// 实现接口方法
func (c *MyClient) Get(url string, result any) error {
	fmt.Printf("正在请求: %s (超时设置: %ds)\n", url, c.Timeout)
	
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("请求失败，状态码: %d", resp.StatusCode)
	}

	// 解析 JSON 到传入的 result 指针中
	return json.NewDecoder(resp.Body).Decode(result)
}

// 4. 接收数据的结构体（注意字段必须大写才能被 json 包解析）
type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func main() {
	// 实例化客户端
	client := &MyClient{
		BaseClient: BaseClient{Timeout: 10},
	}

	var todo Todo
	url := "https://jsonplaceholder.typicode.com/todos/1"

	// 发起请求，注意传入 todo 的指针
	err := client.Get(url, &todo)
	if err != nil {
		fmt.Println("请求出错:", err)
		return
	}

	// 打印结果
	fmt.Println("=== 请求成功 ===")
	fmt.Printf("任务ID: %d\n", todo.ID)
	fmt.Printf("标题: %s\n", todo.Title)
	fmt.Printf("是否完成: %v\n", todo.Completed)
}
```

</details>