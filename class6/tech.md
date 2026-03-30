# Week 6：同步 & 最佳实践

> 类比背景：在拥有真正并发能力的 Go 语言中，如果不做好并发控制，多个 Goroutine 同时读写同一个变量就会引发“竞态条件 (Race Condition)”。本周将学习如何加锁，以及如何优雅地控制并发上下文。

---

## 1. 竞态条件与互斥锁 `sync.Mutex`

> 如果两个 Goroutine 同时尝试修改同一个变量，结果将不可预知。

### 存在竞态问题的代码
```go
var count int

func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    count++ // 多个 goroutine 同时执行这一行，会导致数据丢失
}
```
*你可以用 `go run -race main.go` 来检测代码中是否存在数据竞争！*

### 使用 `sync.Mutex` 加锁
为了保证同一时刻只有一个 Goroutine 能修改数据，我们需要加互斥锁（Mutex）。
```go
import "sync"

var count int
var mu sync.Mutex // 声明一把锁

func increment(wg *sync.WaitGroup) {
    defer wg.Done()
    
    mu.Lock()   // 抢占锁
    count++     // 安全修改
    mu.Unlock() // 释放锁
}
```

---

## 2. 单次执行 `sync.Once`

> 如果有一段代码（比如初始化配置、加载单例实例）哪怕在并发环境下，你也只希望它**执行且仅执行一次**，可以用 `sync.Once`。

```go
var once sync.Once

func initConfig() {
    fmt.Println("加载配置文件... (只执行一次)")
}

func main() {
    var wg sync.WaitGroup
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            // 无论调多少次，initConfig 只会被执行一次
            once.Do(initConfig) 
        }()
    }
    wg.Wait()
}
```

---

## 3. 上下文控制 `context`

> `context` 在 Go 中极为重要！通常用于在 API 请求和数据库查询之间传递**截止时间(Timeout)**、**取消信号(Cancel)**等。可以类比为 JS 中 `AbortController` 的进阶版。

### 带超时的 Context (`WithTimeout`)
```go
import (
    "context"
    "fmt"
    "time"
)

func doWork(ctx context.Context) {
    select {
    case <-time.After(2 * time.Second): // 模拟耗时 2 秒的工作
        fmt.Println("工作完成！")
    case <-ctx.Done(): // 监听 context 取消/超时信号
        fmt.Println("工作被取消或超时：", ctx.Err())
    }
}

func main() {
    // 创建一个 1 秒后自动超时的 context
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
    defer cancel() // 养成好习惯，释放资源

    go doWork(ctx)

    // 等待 3 秒观察输出
    time.Sleep(3 * time.Second) 
}
// 输出：工作被取消或超时： context deadline exceeded
```

---

## 💡 课后综合大题：带超时控制的并发任务调度器

> 🎯 **目的**：结合 `sync.Mutex` 和 `context.WithTimeout`，实现一个安全的并发调度任务。

**题目要求：**

1. 定义一个结构体 `TaskScheduler`：
   - 包含字段 `SuccessCount int` 和 `FailCount int`。
   - 包含一把锁 `sync.Mutex` 用于保护这两个计数字段。
2. 编写方法 `func (t *TaskScheduler) RunTask(ctx context.Context, taskID int)`：
   - 模拟执行任务：有些任务很快（小于超时时间），有些任务很慢。可以使用 `time.Sleep` 模拟，如根据 taskID 是奇数还是偶数来决定睡 1秒还是睡 3秒。
   - 使用 `select` 监听 `ctx.Done()` 或者任务完成通道。
   - 如果完成，需要对 `SuccessCount` 安全加 1。
   - 如果 `ctx` 超时被取消，对 `FailCount` 安全加 1，并打印超时。
3. 在 `main` 中：
   - 初始化 `TaskScheduler`。
   - 开启一个 `sync.WaitGroup`。
   - 设定全局超时：利用 `context.WithTimeout` 创建一个 **2秒** 的 Context。
   - 开启 5 个并发的 `RunTask`（通过 Goroutine）。
   - 等待所有任务结束，打印最终的成功数和失败数。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// 1. 结构体定义
type TaskScheduler struct {
	SuccessCount int
	FailCount    int
	mu           sync.Mutex // 保护上述计数器
}

// 2. 执行任务逻辑
func (ts *TaskScheduler) RunTask(ctx context.Context, taskID int, wg *sync.WaitGroup) {
	defer wg.Done()

	// 使用一个 channel 来通知工作完成
	done := make(chan bool)

	// 后台真正干活的 Goroutine
	go func() {
		// 模拟耗时：偶数任务 1 秒（能完成），奇数任务 3 秒（会超时）
		if taskID%2 == 0 {
			time.Sleep(1 * time.Second)
		} else {
			time.Sleep(3 * time.Second)
		}
		done <- true
	}()

	select {
	case <-done: // 任务在超时前完成了
		ts.mu.Lock()
		ts.SuccessCount++
		ts.mu.Unlock()
		fmt.Printf("任务 %d: 执行成功！\n", taskID)
	case <-ctx.Done(): // Context 超时通知
		ts.mu.Lock()
		ts.FailCount++
		ts.mu.Unlock()
		fmt.Printf("任务 %d: 执行失败 (超时: %v)\n", taskID, ctx.Err())
	}
}

func main() {
	scheduler := &TaskScheduler{}
	var wg sync.WaitGroup

	// 全局超时控制为 2 秒
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	fmt.Println("=== 调度任务开始 ===")
	// 并发 5 个任务
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go scheduler.RunTask(ctx, i, &wg)
	}

	// 阻塞等待
	wg.Wait()

	fmt.Println("=== 调度任务结束 ===")
	fmt.Printf("最终统计 -> 成功: %d, 失败: %d\n", scheduler.SuccessCount, scheduler.FailCount)
}
```

</details>