# Week 8：数据库操作 (MySQL & GORM)

> 类比背景：在 Node.js 中，操作数据库你可能用过底层的 `mysql2`，或者像 `Sequelize` / `Prisma` 这样的 ORM。在 Go 中，我们有标准库 `database/sql`，以及最流行的 ORM 框架 **GORM**。本周重点学习如何使用 GORM。

---

## 1. 原生 `database/sql` 简介

Go 提供了一套数据库标准接口，但它并不提供具体的驱动实现，你需要手动引入驱动（通常用匿名导入 `_`）。

```go
import (
    "database/sql"
    _ "github.com/go-sql-driver/mysql" // 匿名导入 MySQL 驱动
)

func main() {
    // 连接数据库
    db, err := sql.Open("mysql", "user:password@tcp(127.0.0.1:3306)/dbname")
    
    // 执行查询（手写 SQL）
    var name string
    err = db.QueryRow("SELECT name FROM users WHERE id = ?", 1).Scan(&name)
}
```

> **痛点**：原生库需要手写大量的 SQL，并且把结果映射回结构体 (`Scan`) 非常痛苦。因此，绝大多数项目会使用 ORM 框架。

---

## 2. GORM 框架入门

> GORM 是 Go 中最流行、生态最好的全功能 ORM 框架。类比 TS 里的 Prisma 或 Sequelize。

### 安装依赖
```bash
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql
```

### 定义模型 (Model)
在 GORM 中，表结构就是通过 Go 的结构体(Struct) + 标签(Tag) 来定义的。
```go
import "gorm.io/gorm"

type User struct {
    // gorm.Model 是一个内置的结构体，包含 ID, CreatedAt, UpdatedAt, DeletedAt 字段
    gorm.Model 
    
    Username string `gorm:"uniqueIndex;size:50"` // 唯一索引，长度50
    Password string `gorm:"not null"`
    Age      int    `gorm:"default:18"`
}
```

### 连接与自动迁移 (Auto Migrate)
```go
import (
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

func main() {
    dsn := "root:123456@tcp(127.0.0.1:3306)/test_db?charset=utf8mb4&parseTime=True&loc=Local"
    db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        panic("failed to connect database")
    }

    // 自动迁移：根据结构体自动建表、加字段（非常爽！）
    db.AutoMigrate(&User{}) 
}
```

---

## 3. GORM 增删改查 (CRUD)

> 假设 `db` 是已经连接的 `*gorm.DB` 实例。

### 插入 (Create)
```go
// 插入单条
user := User{Username: "john_doe", Password: "123", Age: 25}
result := db.Create(&user) // 插入后 user.ID 会自动被赋上主键值
fmt.Println(result.Error, result.RowsAffected)

// 批量插入
users := []User{{Username: "A"}, {Username: "B"}}
db.Create(&users)
```

### 查询 (Read)
```go
var user User

// 根据主键查询一条 (SELECT * FROM users WHERE id = 1 LIMIT 1)
db.First(&user, 1) 

// 条件查询 (SELECT * FROM users WHERE username = 'john_doe' LIMIT 1)
db.Where("username = ?", "john_doe").First(&user)

// 查询多条
var users []User
db.Where("age > ?", 20).Find(&users)
```

### 更新 (Update)
```go
// 找到对象 -> 修改属性 -> Save
db.First(&user, 1)
user.Age = 30
db.Save(&user) // 保存所有字段

// 按条件部分更新
db.Model(&User{}).Where("username = ?", "john_doe").Update("age", 40)
```

### 删除 (Delete)
```go
// 物理删除或软删除。如果模型包含了 DeletedAt (像 gorm.Model)，Delete 会自动变成软删除 (UPDATE deleted_at)
db.Delete(&User{}, 1) // 删除 ID = 1 
```

---

## 💡 课后综合大题：用户注册与查询系统

> 🎯 **目的**：结合本周的 `GORM` 知识，写一段代码。假设你的 MySQL 已经启动并有相应的数据库。（练习时可以只关注代码逻辑）。

**题目要求：**

1. 定义一个 `Account` 结构体：
   - 包含：`ID uint`（主键），`Email string`（唯一，非空），`Password string`（非空），`IsActive bool`（默认 true）。
2. 在 `main` 函数中：
   - 编写连接 MySQL 的逻辑（DSN 假设为 `root:123456@tcp(127.0.0.1:3306)/my_app`）。
   - 调用 `AutoMigrate` 自动创建 `accounts` 表。
3. 编写注册功能：
   - 尝试插入一条数据：`Email: test@example.com`, `Password: pass123`。
   - 检测返回的 `err`，如果违反唯一索引等报错，打印 "注册失败"。如果成功，打印 "注册成功，分配到的ID: x"。
4. 编写查询与更新功能：
   - 使用 `Where` 查出 `Email` 为 `test@example.com` 的用户记录。
   - 将其 `IsActive` 字段更新为 `false`。

<details>
<summary>👉 点击查看参考答案</summary>

```go
package main

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 1. 定义模型
// GORM 会自动将结构体名复数化并转为蛇形命名作为表名（Account -> accounts）
type Account struct {
	ID       uint   `gorm:"primaryKey"`
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
	IsActive bool   `gorm:"default:true"`
}

func main() {
	// 2. 连接数据库 (请确保本地有 MySQL 并且创建了 my_app 库)
	// DSN: Data Source Name
	dsn := "root:123456@tcp(127.0.0.1:3306)/my_app?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}

	// 自动迁移建表
	fmt.Println("正在自动迁移表结构...")
	db.AutoMigrate(&Account{})

	// 3. 注册功能 (插入数据)
	newAccount := Account{
		Email:    "test@example.com",
		Password: "password123",
		// IsActive 不传会使用默认值 true
	}

	// Create 返回的 result 包含 Error 和 RowsAffected
	result := db.Create(&newAccount)
	if result.Error != nil {
		fmt.Println("❌ 注册失败:", result.Error)
	} else {
		fmt.Printf("✅ 注册成功，分配到的ID: %d\n", newAccount.ID)
	}

	// 4. 查询与更新
	var user Account
	// 根据 Email 查找
	if err := db.Where("email = ?", "test@example.com").First(&user).Error; err != nil {
		fmt.Println("未找到该用户:", err)
	} else {
		fmt.Printf("找到用户: ID=%d, Email=%s, IsActive=%v\n", user.ID, user.Email, user.IsActive)
		
		// 更新字段
		// 注意：更新布尔值类型，推荐使用 map 或 Updates，因为直接传结构体时 false 会被当作零值忽略
		db.Model(&user).Update("is_active", false)
		fmt.Println("✅ 状态更新完毕。")
	}
}
```

</details>