# Week 2：流程控制 & 函数

> 类比背景：有 JavaScript / Node.js 基础

---

## 1. 条件语句 `if/else`

### Go 写法
```go
x := 10
if x > 5 {
    fmt.Println("大于5")
} else if x == 5 {
    fmt.Println("等于5")
} else {
    fmt.Println("小于5")
}
```

### 核心区别（对比 JS）
| 特性 | JS | Go |
|------|----|----|
| 条件括号 | `if (x > 5)` ✅ | `if x > 5` ✅（不需要括号！） |
| 大括号 | 可省略（单行） | **必须有大括号** |

### Go 特有：`if` 初始化语句
```go
// 可以在 if 里声明变量，作用域仅限 if/else 块
if err := doSomething(); err != nil {
    fmt.Println("出错了:", err)
}
```
> 类比 JS：没有对应写法，但很实用，常用于错误处理

---

## 2. 循环 `for`

> ⚠️ **Go 只有 `for`，没有 `while`、`do...while`**

### 三种写法

#### ① 标准 for（类比 JS for）
```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

#### ② 只有条件（类比 JS while）
```go
n := 1
for n < 100 {
    n *= 2
}
```

#### ③ 无限循环（类比 JS while(true)）
```go
for {
    // 死循环，用 break 跳出
    break
}
```

#### ④ `for range`（类比 JS forEach / for...of）
```go
nums := []int{1, 2, 3}
for i, v := range nums {
    fmt.Println(i, v) // 索引, 值
}

// 只要值，忽略索引用 _
for _, v := range nums {
    fmt.Println(v)
}
```

---

## 3. `switch` 语句

### Go 写法
```go
day := "Monday"
switch day {
case "Saturday", "Sunday":
    fmt.Println("周末")
case "Monday":
    fmt.Println("星期一")
default:
    fmt.Println("工作日")
}
```

### 核心区别（对比 JS）
| 特性 | JS | Go |
|------|----|----|
| 自动 break | ❌ 需手动写 | ✅ **自动 break** |
| 穿透 | `fallthrough` 是默认行为 | 需显式写 `fallthrough` 才穿透 |
| 无表达式 switch | 需要 `switch(true)` | 直接 `switch {}` 即可 |

```go
// 无表达式 switch（类比 if/else if 链）
x := 42
switch {
case x < 0:
    fmt.Println("负数")
case x == 0:
    fmt.Println("零")
default:
    fmt.Println("正数")
}
```

---

## 4. 函数

### 基础函数
```go
func add(a int, b int) int {
    return a + b
}

// 参数类型相同可以简写
func add(a, b int) int {
    return a + b
}
```

### ⭐ 多返回值（Go 独有特性）
```go
// 类比 JS：return { result, err } 然后解构
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("除数不能为零")
    }
    return a / b, nil
}

// 调用
result, err := divide(10, 2)
if err != nil {
    fmt.Println("错误:", err)
} else {
    fmt.Println("结果:", result)
}
```

### 命名返回值
```go
func minMax(arr []int) (min, max int) {
    min, max = arr[0], arr[0]
    for _, v := range arr {
        if v < min { min = v }
        if v > max { max = v }
    }
    return // 裸 return，自动返回命名变量
}
```

### 可变参数函数（Variadic）
```go
// 类比 JS 的 ...args
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum(1, 2, 3)       // 直接传
sum([]int{1,2,3}...) // 展开 slice 传入，类比 JS 的 ...arr
```

### 匿名函数 & 闭包
```go
// 类比 JS 箭头函数/闭包
add := func(a, b int) int {
    return a + b
}
fmt.Println(add(3, 4))

// 立即执行函数（IIFE）
func() {
    fmt.Println("立即执行")
}()
```

---

## 5. 错误处理

> Go 没有 `try/catch`，错误是**普通的返回值**，必须显式处理

### 核心模式
```go
// error 是内置接口类型
result, err := someFunction()
if err != nil {
    // 处理错误
    fmt.Println("出错:", err)
    return
}
// 继续使用 result
```

### 创建错误
```go
import "errors"
import "fmt"

// 方式1：errors.New
err := errors.New("出错了")

// 方式2：fmt.Errorf（支持格式化，推荐）
err := fmt.Errorf("文件 %s 不存在", filename)
```

### 对比 JS try/catch
```js
// JS
try {
    const result = doSomething()
} catch (err) {
    console.error(err)
}
```
```go
// Go
result, err := doSomething()
if err != nil {
    fmt.Println(err)
}
```

> 🔑 **思维转变**：Go 的错误处理更"显式"，错误是数据流的一部分，不是异常打断

---

## 6. `defer` 延迟执行

> 类比 JS 的 `finally`，但更灵活

```go
func readFile(filename string) {
    file, err := os.Open(filename)
    if err != nil {
        return
    }
    defer file.Close() // 函数结束时自动执行，无论是否出错

    // ... 读取文件逻辑
}
```

### 关键特性
- `defer` 语句在函数**返回前**执行
- 多个 `defer` **后进先出（LIFO）**执行
- `defer` 时参数已求值（快照）

```go
// 多个 defer 的执行顺序
func example() {
    defer fmt.Println("3") // 最后执行
    defer fmt.Println("2") // 第二执行
    defer fmt.Println("1") // 最先执行
}
// 输出顺序：1 → 2 → 3
```

---

## 知识点速查表

| 概念 | Go 写法 | JS 对比 |
|------|---------|---------|
| if 条件 | `if x > 0 {}` | `if (x > 0) {}` |
| while 循环 | `for n < 100 {}` | `while (n < 100) {}` |
| 无限循环 | `for {}` | `while(true) {}` |
| 遍历数组 | `for i, v := range arr` | `arr.forEach((v,i) => {})` |
| switch 自动break | ✅ 默认 | ❌ 需手动 |
| 多返回值 | `return a, b` | `return {a, b}`（对象） |
| 错误处理 | `if err != nil` | `try/catch` |
| 清理资源 | `defer file.Close()` | `finally {}` |

---

## 💡 课后综合大题：员工薪资与考勤计算系统

> 🎯 **目的**：通过一个完整的业务场景，将本节课学习的 `if/else`、`for` 循环、`switch`、函数（多返回值、可变参数、匿名函数/闭包）、错误处理以及 `defer` 结合起来。

**题目要求：**

请使用 Go 语言实现一个简单的程序，完成以下功能：

1. **(`defer`)**：
   在 `main` 函数开头使用 `defer` 打印一条日志：`"=== 薪资与考勤计算系统运行结束 ==="`，确保程序结束时一定会输出。
2. **(函数与多返回值、错误处理)**：
   编写函数 `calculateBaseSalary(hours int, rate float64) (float64, error)`。
   - 规则：计算基础薪资 (`hours * rate`)。
   - 错误处理：如果 `hours < 0` 或 `rate < 0`，则返回 `0` 和一个错误（提示："工作时间或时薪不能为负数"）。
3. **(`switch` 分支)**：
   编写函数 `getBonusMultiplier(level string) float64`。
   - 规则：根据绩效评级返回奖金倍数。`"A"` -> `1.5`，`"B"` -> `1.2`，`"C"` -> `1.0`，其他默认 -> `0.8`。
4. **(`for range` 循环与 `if/else`)**：
   在 `main` 中，给定一个员工一周每天的工时数组，例如 `workHours := []int{8, 10, 9, 7, 8}`。
   - 遍历该数组计算一周总工时。
   - 如果某天的工时 `> 8` 小时，请打印提示：`"第 X 天加班了，工作时长: Y 小时"`。
5. **(可变参数函数)**：
   编写函数 `calculateTotalCost(costs ...float64) float64`，用于接收任意数量的薪资支出并求和，返回公司总的人力成本。
6. **(匿名函数/闭包)**：
   在 `main` 中定义一个匿名函数并赋值给变量 `printReport`，接收员工姓名、总工时和最终薪资，并格式化打印输出这名员工的最终报表。

**尝试自己先动手写代码，然后再看参考答案！**

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"errors"
	"fmt"
)

// 2. 函数与多返回值、错误处理
func calculateBaseSalary(hours int, rate float64) (float64, error) {
	if hours < 0 || rate < 0 {
		return 0, errors.New("工作时间或时薪不能为负数")
	}
	return float64(hours) * rate, nil
}

// 3. switch 分支
func getBonusMultiplier(level string) float64 {
	switch level {
	case "A":
		return 1.5
	case "B":
		return 1.2
	case "C":
		return 1.0
	default:
		return 0.8
	}
}

// 5. 可变参数函数
func calculateTotalCost(costs ...float64) float64 {
	total := 0.0
	for _, c := range costs {
		total += c
	}
	return total
}

func main() {
	// 1. defer
	defer fmt.Println("=== 薪资与考勤计算系统运行结束 ===")

	employeeName := "张三"
	level := "B"
	hourlyRate := 100.0
	workHours := []int{8, 10, 9, 7, 8} // 一周工时

	// 6. 匿名函数/闭包
	printReport := func(name string, totalHours int, finalSalary float64) {
		fmt.Printf("\n--- 【%s】的周报表 ---\n", name)
		fmt.Printf("总工时: %d 小时\n", totalHours)
		fmt.Printf("最终薪资: %.2f 元\n", finalSalary)
		fmt.Println("-----------------------")
	}

	// 4. for range 循环与 if/else
	totalHours := 0
	for i, h := range workHours {
		totalHours += h
		if h > 8 {
			fmt.Printf("提示：第 %d 天加班了，工作时长: %d 小时\n", i+1, h)
		}
	}

	// 计算基础薪资并处理错误
	baseSalary, err := calculateBaseSalary(totalHours, hourlyRate)
	if err != nil {
		fmt.Println("计算基础薪资出错:", err)
		return
	}

	// 获取奖金倍数
	multiplier := getBonusMultiplier(level)
	finalSalary := baseSalary * multiplier

	// 打印个人报表
	printReport(employeeName, totalHours, finalSalary)

	// 计算公司总支出（假设有多个员工薪资，此处仅演示可变参数函数）
	companyCost := calculateTotalCost(finalSalary, 8500.0, 12000.5)
	fmt.Printf("\n公司本周总人力成本: %.2f 元\n\n", companyCost)
}
```

</details>
