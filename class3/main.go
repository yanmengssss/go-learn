package main

import (
	"fmt"
	"slices"
)

type Student struct {
	ID   int
	Name string
	Age  int
}

type System struct {
	Students []Student
}

// 增加学生
func (s *System) Add(student Student) {
	s.Students = append(s.Students, student)
}

// 查找学生：使用 slices.IndexFunc 替代手写 for 循环
// 返回指针 *Student，这样找不到时就可以返回 nil
func (s *System) Find(id int) *Student {
	index := slices.IndexFunc(s.Students, func(stu Student) bool {
		return stu.ID == id
	})
	
	if index != -1 {
		return &s.Students[index]
	}
	return nil
}

// 删除学生：使用 slices.IndexFunc 和 slices.Delete
func (s *System) Delete(id int) bool {
	index := slices.IndexFunc(s.Students, func(stu Student) bool {
		return stu.ID == id
	})

	if index != -1 {
		s.Students = slices.Delete(s.Students, index, index+1)
		return true
	}
	return false
}

// 打印所有学生
func (s *System) PrintAll() {
	for _, student := range s.Students {
		fmt.Println(student)
	}
}

func main() {
	system := System{
		Students: []Student{
			{ID: 1, Name: "Alice", Age: 20},
			{ID: 2, Name: "Bob", Age: 22},
			{ID: 3, Name: "Charlie", Age: 24},
		},
	}

	system.Add(Student{ID: 4, Name: "David", Age: 26})

	// 查找并判断是否为 nil
	if student := system.Find(1); student != nil {
		fmt.Printf("找到了: %+v\n", *student)
	}

	if system.Delete(2) {
		fmt.Println("删除成功")
	}

	system.PrintAll()
}
