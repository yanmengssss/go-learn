# Week 5：Goroutine & Channel (并发编程核心)

> 类比背景：在 Node.js 中，并发依靠单线程的 Event Loop + 异步（Promise/async-await）。而 Go 语言天生支持真正的并发，它的核心是轻量级线程 **Goroutine** 和通信管道 **Channel**。

---

## 1. Goroutine

> Goroutine 是 Go 运行时的轻量级线程。启动一个 Goroutine 的开销极小（约 2KB 内存），你可以在一个程序里轻松启动成千上万个 Goroutine。

### 启动 Goroutine
只需在函数调用前加一个 `go` 关键字。
```go
func printNumbers() {
    for i := 1; i <= 3; i++ {
        fmt.Println(i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    // 开启一个 Goroutine 并发执行
    go printNumbers() 
    
    // 主 Goroutine 继续执行
    fmt.Println("Main routine")
    
    // 等待一下，否则 main 结束，所有 Goroutine 都会被迫终止
    time.Sleep(500 * time.Millisecond) 
}
```

---

## 2. sync.WaitGroup

> `time.Sleep` 等待是不靠谱的。如果你想等待一组 Goroutine 全部执行完毕，应该使用 `sync.WaitGroup`（类比 JS 中的 `Promise.all`）。

```go
import "sync"

func worker(id int, wg *sync.WaitGroup) {
    defer wg.Done() // 函数结束时通知 WaitGroup 计数减 1
    fmt.Printf("Worker %d starting\n", id)
    time.Sleep(time.Second)
    fmt.Printf("Worker %d done\n", id)
}

func main() {
    var wg sync.WaitGroup

    for i := 1; i <= 3; i++ {
        wg.Add(1) // 启动前，计数加 1
        go worker(i, &wg) // 注意传入指针！
    }

    wg.Wait() // 阻塞直到计数变为 0
    fmt.Println("All workers finished")
}
```

---

## 3. Channel (通道)

> "不要通过共享内存来通信，而应通过通信来共享内存。" —— Go 并发哲学
> Channel 就像是一个传送带，让 Goroutine 之间安全地传递数据（类比 Node.js 的消息队列或 EventEmitter）。

### 基本使用
```go
func main() {
    // 创建一个传递 int 的无缓冲 Channel
    ch := make(chan int)

    go func() {
        fmt.Println("Goroutine: 发送数据")
        ch <- 42 // 发送数据到 channel
    }()

    // 阻塞在这里，直到从 channel 中接收到数据
    val := <-ch 
    fmt.Println("Main: 收到数据", val)
}
```

### 缓冲与遍历
```go
// 创建一个容量为 2 的带缓冲 Channel
ch := make(chan string, 2)
ch <- "Hello"
ch <- "World"
close(ch) // 发送完毕后关闭 Channel

// 遍历 Channel
for msg := range ch {
    fmt.Println(msg)
}
```

---

## 4. Select

> `select` 专门用于处理多个 Channel 的并发操作，它的语法看起来像 `switch`。（类比 JS 中的 `Promise.race`，谁先好就执行谁）。

```go
func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)

    go func() {
        time.Sleep(1 * time.Second)
        ch1 <- "消息来自 1"
    }()

    go func() {
        time.Sleep(2 * time.Second)
        ch2 <- "消息来自 2"
    }()

    // 谁先来就处理谁
    select {
    case msg1 := <-ch1:
        fmt.Println(msg1)
    case msg2 := <-ch2:
        fmt.Println(msg2)
    case <-time.After(3 * time.Second): // 超时控制
        fmt.Println("超时了！")
    }
}
```

---

## 💡 课后综合大题：并发爬虫（批量 URL 抓取）

> 🎯 **目的**：结合 `Goroutine`、`WaitGroup` 和 `Channel`，实现一个并发请求多个网址并汇总结果的工具。

**题目要求：**

1. 给定一个 URL 列表：`[]string{"https://httpbin.org/get", "https://jsonplaceholder.typicode.com/posts/1", "https://api.github.com"}`。
2. 编写一个函数 `fetch(url string, wg *sync.WaitGroup, ch chan<- string)`。
   - 使用 `http.Get` 请求 URL。
   - 读取响应状态码，将 `"URL: 状态码"` 格式的字符串发送到 Channel 中。
   - 必须使用 `defer wg.Done()`。
3. 在 `main` 中：
   - 实例化 `WaitGroup` 和 `Channel`。
   - 循环 `URL` 列表，为每个 URL 启动一个 `go fetch(...)`。
   - **关键点**：你需要额外启动一个专门的 Goroutine 来执行 `wg.Wait()`，并在等待结束后关闭 `Channel` (`close(ch)`)，否则主线程读取时可能会死锁。
   - 在主 `Goroutine` 中，使用 `for range` 读取 Channel 中的结果并打印。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// 发起请求，将结果发送给 channel
func fetch(url string, wg *sync.WaitGroup, ch chan<- string) {
	defer wg.Done()

	// 记录开始时间以观察并发效果
	start := time.Now()
	resp, err := http.Get(url)
	
	if err != nil {
		ch <- fmt.Sprintf("❌ %s - 请求失败: %v", url, err)
		return
	}
	defer resp.Body.Close()

	duration := time.Since(start)
	ch <- fmt.Sprintf("✅ %s - 状态码: %d (耗时: %v)", url, resp.StatusCode, duration)
}

func main() {
	urls := []string{
		"https://httpbin.org/get",
		"https://jsonplaceholder.typicode.com/posts/1",
		"https://api.github.com",
	}

	var wg sync.WaitGroup
	// 创建 channel 接收结果
	results := make(chan string, len(urls))

	// 1. 并发启动请求
	for _, url := range urls {
		wg.Add(1)
		go fetch(url, &wg, results)
	}

	// 2. 专门启动一个 Goroutine 用于等待并关闭 channel
	// 为什么不直接在 main 里 wg.Wait() 然后 close？
	// 因为如果在 main 里 Wait，后面的 for range 读取就会被卡住，导致死锁。
	// 将 Wait 放进后台，主线程就可以立刻去循环读取 channel 了。
	go func() {
		wg.Wait()
		close(results) // 所有请求结束，关闭 channel
	}()

	// 3. 读取结果
	fmt.Println("=== 爬虫任务开始 ===")
	for res := range results {
		fmt.Println(res)
	}
	fmt.Println("=== 爬虫任务结束 ===")
}
```

</details>