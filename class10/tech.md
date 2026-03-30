# Week 10：测试 & 工具

> 类比背景：在前端我们会使用 `Jest`、`Mocha` 等工具来编写单元测试，并且需要配置一系列 Babel 或者 Webpack 插件才能跑起来。Go 语言将测试工具**直接内置在语言标准库中**。

---

## 1. 编写单元测试 (`go test`)

> 在 Go 中，测试文件必须以 `_test.go` 结尾，测试函数必须以 `Test` 开头，并接收 `*testing.T` 参数。

### 被测代码 (`math.go`)
```go
package main

func Add(a, b int) int {
    return a + b
}
```

### 测试代码 (`math_test.go`)
```go
package main

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5
    
    if result != expected {
        // t.Errorf 会报错，并导致该测试用例失败
        t.Errorf("Add(2, 3) = %d; 预期是 %d", result, expected)
    }
}
```

### 运行测试
终端执行命令：
```bash
go test       # 运行当前目录下的所有测试
go test -v    # 显示详细信息（打印每个测试函数的运行状态）
```

---

## 2. 断言库：Testify

> 原生的测试需要写大量的 `if result != expected { t.Errorf(...) }`。为了像 Jest 那样有漂亮的 `expect(result).toEqual(expected)` 的体验，我们可以使用开源社区最火的断言库：**Testify**。

### 安装
```bash
go get github.com/stretchr/testify/assert
```

### 使用
```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestAddWithTestify(t *testing.T) {
    result := Add(2, 3)
    
    // 一行搞定，代码更整洁
    assert.Equal(t, 5, result, "它们应该是相等的")
    
    // 还可以断言其他的
    assert.NotNil(t, result)
    assert.True(t, result > 0)
}
```

---

## 3. 基准测试 (Benchmark)

> Go 还可以用来跑代码性能测试！这是前端界很少有的原生能力。它可以告诉你某段代码每秒能执行多少次、每次花费多少纳秒。

### 编写基准测试
测试函数以 `Benchmark` 开头，并接收 `*testing.B` 参数。
```go
func BenchmarkAdd(b *testing.B) {
    // b.N 是框架自动调整的一个巨大的数字，用于持续执行以求平均耗时
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}
```

### 运行基准测试
```bash
go test -bench=. 
# 输出结果示例：
# BenchmarkAdd-8   1000000000   0.3140 ns/op
# (在 8 核 CPU 上跑了 10亿次，平均每次耗时 0.314 纳秒)
```

---

## 4. 常见代码检查工具

像前端的 ESLint 一样，Go 也有非常强大的 linter。

1. **`go vet`**：标准库自带工具。执行 `go vet ./...` 会扫描代码中明显的潜在错误（如没用的变量、错误的 printf 格式等）。
2. **`golangci-lint`**：社区最强大的聚合检查工具，聚合了上百个 linter。大多数现代 Go 项目都会在 CI/CD 中配置它。

---

## 💡 课后综合大题：编写一个切片反转函数的测试

> 🎯 **目的**：体验真正的 TDD (测试驱动开发) 流程，先看清题目要求，然后体会如何编写完备的表驱动测试。

**题目要求：**

1. 编写一个工具函数 `ReverseInts(arr []int) []int`，它接收一个整型切片，返回它反转后的切片。
2. 编写测试文件：
   - 使用 `Testify` 断言库。
   - 运用“表驱动测试”的思维（把测试数据做成一个结构体切片并遍历，这是 Go 最推荐的测试写法）。
   - 准备以下三个测试案例：
     - 测试正常切片 `[]int{1, 2, 3}` -> 应该等于 `[]int{3, 2, 1}`
     - 测试空切片 `[]int{}` -> 应该等于 `[]int{}`
     - 测试单个元素 `[]int{5}` -> 应该等于 `[]int{5}`

<details>
<summary>👉 点击查看参考答案</summary>

**工具函数文件：`utils.go`**
```go
package utils

func ReverseInts(arr []int) []int {
	// 创建一个新切片来存储反转结果，避免修改原切片
	res := make([]int, len(arr))
	for i, v := range arr {
		res[len(arr)-1-i] = v
	}
	return res
}
```

**测试文件：`utils_test.go`**
```go
package utils

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestReverseInts(t *testing.T) {
	// 表驱动测试（Table-Driven Tests）的数据准备
	tests := []struct {
		name     string // 用例名称
		input    []int  // 输入
		expected []int  // 期望输出
	}{
		{"正常多个元素", []int{1, 2, 3}, []int{3, 2, 1}},
		{"空切片", []int{}, []int{}},
		{"单个元素", []int{5}, []int{5}},
	}

	for _, tt := range tests {
		// t.Run 用于运行子测试，失败时可以清楚看到是哪个 name 的用例失败了
		t.Run(tt.name, func(t *testing.T) {
			result := ReverseInts(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
```

</details>