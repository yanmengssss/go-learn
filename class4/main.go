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