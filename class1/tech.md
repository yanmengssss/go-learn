# Class 1 — Week 1：Hello Go World

> 背景：你有 JavaScript / Node.js 基础，本文会大量类比 JS，让你快速建立 Go 语法的直觉。

---

## 一、安装 Go & 环境配置

### 安装

```bash
brew install go
```

验证安装成功：

```bash
go version
# 输出类似：go version go1.22.0 darwin/arm64
```

### GOPATH & GOROOT

| 概念 | 含义 | 类比 JS |
|------|------|---------|
| `GOROOT` | Go 语言本身的安装目录（通常不需要手动设置） | 类似 Node.js 的安装路径 |
| `GOPATH` | 你的工作区目录，默认是 `~/go` | 类似你的项目根目录 |

现代 Go（1.11 之后）用 **Go Modules** 管理依赖，基本不需要关心 GOPATH，了解即可。

### 编辑器配置

推荐 VS Code + Go 插件（`golang.go`），它内置了 **gopls**（Go 语言服务器）：

- 自动补全
- 保存时自动格式化（`gofmt`）
- 错误提示

类比 JS：相当于 ESLint + Prettier + TypeScript 语言服务一体化。

---

## 二、第一个 Go 程序

新建文件 `main.go`：

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go World!")
}
```

运行：

```bash
go run main.go
```

### 关键概念解析

| Go 写法 | 类比 JS |
|---------|---------|
| `package main` | 类比 `index.js` 入口文件 |
| `import "fmt"` | 类比 `const fmt = require('fmt')` 或 ES Module `import` |
| `func main()` | 类比 `function main()` — 程序入口函数 |
| `fmt.Println(...)` | 类比 `console.log(...)` |

**⚠️ 注意：**
- Go 程序必须有 `package main` + `func main()` 才能执行
- 导入了但未使用的包，**编译会报错**（JS 不会）
- Go 不需要分号，**换行即语句结束**

---

## 三、变量声明

### 方式一：`var` 声明（完整写法）

```go
var name string = "Alice"
var age int = 25
var isStudent bool = true
```

类比 JS：
```js
let name = "Alice"
let age = 25
const isStudent = true
```

### 方式二：`:=` 短声明（最常用）

```go
name := "Alice"      // 自动推断类型为 string
age := 25            // 自动推断类型为 int
score := 98.5        // 自动推断类型为 float64
```

**`:=` 是 Go 最常用的变量声明方式**，类比 JS 的 `let` 加自动类型推断。

> 区别：`:=` 只能在**函数内部**使用，`var` 可以在包级别使用。

### 多变量声明

```go
// 一次声明多个
var a, b, c int = 1, 2, 3

// 短声明多个
x, y := 10, 20

// 批量 var 声明（推荐用于包级变量）
var (
    host string = "localhost"
    port int    = 8080
)
```

### 零值（Zero Value）

Go 不像 JS 有 `undefined`，**所有变量都有默认零值**：

| 类型 | 零值 |
|------|------|
| `int` | `0` |
| `float64` | `0.0` |
| `string` | `""` |
| `bool` | `false` |
| 指针、slice、map | `nil` |

```go
var count int     // count == 0，不是 undefined！
var msg string    // msg == ""
var ok bool       // ok == false
```

---

## 四、基础类型

Go 是**强类型语言**，和 JS 的动态类型有本质区别。

### 整数

```go
var a int   = 42        // 平台相关（64位系统上是 int64）
var b int8  = 127       // -128 ~ 127
var c int32 = 2147483647
var d int64 = 9223372036854775807

// 无符号整数
var e uint = 42
```

> 日常使用大多数情况直接用 `int` 即可。

### 浮点数

```go
var pi float64 = 3.14159
var e float32  = 2.718
```

> Go **没有隐式类型转换**，float32 和 float64 不能直接运算：
```go
var x float32 = 1.5
var y float64 = 2.5
// z := x + y  // ❌ 编译报错！
z := float64(x) + y  // ✅ 需要显式转换
```

### 字符串

```go
name := "Alice"
greeting := "Hello, " + name   // 字符串拼接用 +

// 多行字符串用反引号（原始字符串）
sql := `
    SELECT *
    FROM users
    WHERE age > 18
`
```

类比 JS 的模板字符串，但 Go 的反引号字符串**不支持变量插值**，需要用 `fmt.Sprintf`：

```go
msg := fmt.Sprintf("Hello, %s! You are %d years old.", name, age)
```

常用字符串格式化动词：

| 动词 | 含义 | 示例 |
|------|------|------|
| `%s` | 字符串 | `"Alice"` |
| `%d` | 整数 | `42` |
| `%f` | 浮点数 | `3.14` |
| `%.2f` | 保留2位小数 | `3.14` |
| `%v` | 任意类型（通用） | 很常用 |
| `%T` | 打印变量类型 | `int`, `string`... |
| `%+v` | 打印结构体字段名+值 | 调试常用 |

### 布尔值

```go
isOK := true
isFail := false

// Go 没有 truthy/falsy！0、""、nil 都不能当 bool 用
// if 0 { }  // ❌ 编译报错
```

### 类型转换

Go **不做隐式类型转换**，必须显式：

```go
var i int = 42
var f float64 = float64(i)    // int → float64
var s string = fmt.Sprintf("%d", i)  // int → string，推荐
// 或者
s2 := strconv.Itoa(i)        // strconv 包专门处理数字↔字符串

var age string = "18"
n, err := strconv.Atoi(age)  // string → int，注意有 err 返回！
if err != nil {
    fmt.Println("转换失败:", err)
}
```

---

## 五、格式化输出

### `fmt.Println` vs `fmt.Printf`

```go
name := "Alice"
age := 25

// Println：自动换行，空格分隔多个参数
fmt.Println("Hello,", name, "Age:", age)
// 输出：Hello, Alice Age: 25

// Printf：格式化字符串，不自动换行
fmt.Printf("Hello, %s! Age: %d\n", name, age)
// 输出：Hello, Alice! Age: 25

// Sprintf：格式化为字符串（不打印，返回字符串）
msg := fmt.Sprintf("User: %s", name)
fmt.Println(msg)
```

类比 JS：

| Go | JS |
|----|----|
| `fmt.Println("a", "b")` | `console.log("a", "b")` |
| `fmt.Printf("%s\n", s)` | 类似 `process.stdout.write()` |
| `fmt.Sprintf(...)` | `` `template ${literal}` `` |

---

## 六、实战练习：命令行计算器

综合运用本周所有知识点，写一个命令行计算器：

```go
package main

import (
    "fmt"
    "os"
    "strconv"
)

func main() {
    // 从命令行读取输入
    fmt.Print("请输入第一个数字: ")
    var input1 string
    fmt.Scan(&input1)

    fmt.Print("请输入运算符 (+, -, *, /): ")
    var op string
    fmt.Scan(&op)

    fmt.Print("请输入第二个数字: ")
    var input2 string
    fmt.Scan(&input2)

    // 字符串 → 浮点数
    a, err := strconv.ParseFloat(input1, 64)
    if err != nil {
        fmt.Println("输入错误:", err)
        os.Exit(1)
    }

    b, err := strconv.ParseFloat(input2, 64)
    if err != nil {
        fmt.Println("输入错误:", err)
        os.Exit(1)
    }

    // 计算
    var result float64
    switch op {
    case "+":
        result = a + b
    case "-":
        result = a - b
    case "*":
        result = a * b
    case "/":
        if b == 0 {
            fmt.Println("错误：除数不能为 0")
            os.Exit(1)
        }
        result = a / b
    default:
        fmt.Println("不支持的运算符:", op)
        os.Exit(1)
    }

    fmt.Printf("结果：%.2f %s %.2f = %.2f\n", a, op, b, result)
}
```

运行方式：

```bash
go run main.go
```

---

## 七、Week 1 知识点速查表

| 知识点 | Go 写法 | JS 对比 |
|--------|---------|---------|
| 打印输出 | `fmt.Println("hello")` | `console.log("hello")` |
| 变量声明 | `name := "Alice"` | `let name = "Alice"` |
| 常量 | `const PI = 3.14` | `const PI = 3.14` |
| 字符串拼接 | `"Hello, " + name` | `"Hello, " + name` |
| 格式化字符串 | `fmt.Sprintf("%s is %d", s, n)` | `` `${s} is ${n}` `` |
| 类型转换 | `float64(i)` | 无需（动态类型） |
| 字符串→整数 | `strconv.Atoi("42")` | `parseInt("42")` |
| 整数→字符串 | `strconv.Itoa(42)` | `String(42)` |

---

## 八、Go 思维 vs JS 思维（Week 1 重点）

| JS 习惯 | Go 的正确做法 |
|---------|-------------|
| `var x` 不赋值，默认 `undefined` | Go 有零值，`var x int` 默认是 `0` |
| 不同类型可以隐式比较、运算 | Go **必须显式类型转换** |
| 导入了不用没关系 | Go **未使用的 import 会编译报错** |
| 声明了不用没关系 | Go **未使用的变量会编译报错** |
| `;` 可选 | Go **不写分号**，编译器自动处理 |
