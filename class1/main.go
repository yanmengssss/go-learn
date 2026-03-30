package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Print("请输入第一个数字")
	var number1 string
	fmt.Scan(&number1)
	fmt.Print("请输入第二个数字")
	var number2 string
	fmt.Scan(&number2)
	fmt.Print("请输入运算符")
	var operator string
	fmt.Scan(&operator)
	number1Int, err1 := strconv.Atoi(number1)
	number2Int, err2 := strconv.Atoi(number2)
	if err1 != nil || err2 != nil {
		fmt.Println("输入错误")
		return
	}
	switch operator {
	case "+":
		fmt.Println(number1Int + number2Int)
	case "-":
		fmt.Println(number1Int - number2Int)
	case "*":
		fmt.Println(number1Int * number2Int)
	case "/":
		fmt.Println(number1Int / number2Int)
	default:
		fmt.Println("运算符错误")
	}
}
