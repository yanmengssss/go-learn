# Week 3：数据结构（数组、切片、Map、结构体、指针与方法）

> 类比背景：有 JavaScript / Node.js 基础。本周将学习 Go 语言中最核心的数据结构和面向对象的基础。

---

## 1. 数组与切片 (Array & Slice)

> JS 中的数组是动态的，而 Go 中区分了定长的**数组**和动态的**切片**。实际开发中 99% 都在用切片。

### 数组（定长）
```go
// 声明一个长度为 3 的 int 数组
var arr [3]int 
arr[0] = 10
arr2 := [3]string{"apple", "banana", "cherry"}
```

### 切片 Slice（动态，类比 JS Array）
```go
// 声明并初始化切片（不写长度）
s1 := []int{1, 2, 3}

// 使用 make 提前分配内存（推荐）: make([]类型, 长度, 容量)
s2 := make([]int, 0, 10) 

// 追加元素 append (类比 JS 的 push)
s2 = append(s2, 1)
s2 = append(s2, 2, 3)

// 展开追加 (类比 JS 的 push(...arr))
s2 = append(s2, s1...)
```

---

## 2. 映射 (Map)

> 类比 JS 的 `Object` 或 `Map`，用于存储键值对。

```go
// 使用 make 创建
userAge := make(map[string]int)

// 初始化并赋值
m := map[string]string{
    "name": "Alex",
    "role": "Admin",
}

// 增 / 改
userAge["Alice"] = 25

// 查（多返回值特性，ok 表示是否存在）
age, ok := userAge["Bob"]
if !ok {
    fmt.Println("找不到Bob")
}

// 删 (类比 delete obj.key)
delete(userAge, "Alice")
```

---

## 3. 指针 (Pointers)

> JS 中没有显式的指针（只有值传递和引用传递）。Go 允许显式操作内存地址，且**函数参数默认全是值传递（拷贝）**。

- `&`：取地址
- `*`：解引用（根据地址取值/修改值）

```go
func addOne(n *int) {
    *n++ // 修改指针指向的值
}

func main() {
    x := 5
    addOne(&x) // 传入地址
    fmt.Println(x) // 变成 6
}
```

---

## 4. 结构体 (Struct)

> Go 没有 `class`，用结构体来定义复杂的数据类型。类比 JS 的对象字面量或 TS 的 `interface`/`type`。

```go
type Student struct {
    ID    int
    Name  string
    Score float64
}

func main() {
    // 实例化（推荐指定字段名）
    s1 := Student{
        ID:    1,
        Name:  "Alice",
        Score: 95.5,
    }
    fmt.Println(s1.Name)
}
```

---

## 5. 方法 (Method)

> 给结构体绑定方法。在函数名前加一个**接收者 (Receiver)**，类比 JS 里的 `this`。

```go
// ⚠️ 指针接收者：可以修改结构体内部的数据，且避免大对象拷贝
func (s *Student) UpdateScore(newScore float64) {
    s.Score = newScore // 底层自动解引用 (*s).Score
}

func main() {
    s := Student{ID: 1, Name: "Bob", Score: 80}
    s.UpdateScore(90) // 修改成功
}
```

---

## 💡 课后综合大题：学生管理系统

> 🎯 **目的**：结合本周的**切片、结构体、指针、方法**，实现一个简单的学生管理系统（增删改查）。

**题目要求：**

1. 定义 `Student` 结构体，包含 `ID` (int), `Name` (string), `Age` (int)。
2. 定义 `System` 结构体，包含一个 `Students` 字段（类型为 `[]Student` 切片）。
3. 为 `System` 编写以下**指针接收者方法**：
   - `Add(s Student)`：添加一个学生到切片。
   - `UpdateAge(id int, newAge int) bool`：根据 ID 查找学生并修改年龄，成功返回 true，找不到返回 false。（提示：修改切片内元素需要通过索引 `sys.Students[i].Age = newAge`）
   - `Delete(id int) bool`：根据 ID 删除学生。（提示：使用 `append(slice[:i], slice[i+1:]...)` 来删除切片元素）
   - `PrintAll()`：遍历打印所有学生信息。
4. 在 `main` 函数中测试上述所有功能。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import "fmt"

// 1. 定义学生结构体
type Student struct {
	ID   int
	Name string
	Age  int
}

// 2. 定义系统结构体
type System struct {
	Students []Student
}

// 3. 添加学生
func (sys *System) Add(s Student) {
	sys.Students = append(sys.Students, s)
	fmt.Printf("✅ 添加成功: %s\n", s.Name)
}

// 4. 更新年龄
func (sys *System) UpdateAge(id int, newAge int) bool {
	for i := range sys.Students {
		if sys.Students[i].ID == id {
			sys.Students[i].Age = newAge
			fmt.Printf("✅ 更新成功: ID %d 的年龄改为 %d\n", id, newAge)
			return true
		}
	}
	fmt.Printf("❌ 更新失败: 找不到 ID %d\n", id)
	return false
}

// 5. 删除学生
func (sys *System) Delete(id int) bool {
	for i, s := range sys.Students {
		if s.ID == id {
			// 删除切片中索引为 i 的元素
			sys.Students = append(sys.Students[:i], sys.Students[i+1:]...)
			fmt.Printf("✅ 删除成功: %s\n", s.Name)
			return true
		}
	}
	fmt.Printf("❌ 删除失败: 找不到 ID %d\n", id)
	return false
}

// 6. 打印所有学生
func (sys *System) PrintAll() {
	fmt.Println("=== 学生列表 ===")
	if len(sys.Students) == 0 {
		fmt.Println("暂无学生")
	}
	for _, s := range sys.Students {
		fmt.Printf("ID: %d | 姓名: %s | 年龄: %d\n", s.ID, s.Name, s.Age)
	}
	fmt.Println("================")
}

func main() {
	sys := System{
		Students: make([]Student, 0),
	}

	sys.Add(Student{ID: 1, Name: "Alice", Age: 20})
	sys.Add(Student{ID: 2, Name: "Bob", Age: 22})
	
	sys.PrintAll()

	sys.UpdateAge(1, 21)
	sys.Delete(2)
	
	sys.PrintAll()
}
```

</details>