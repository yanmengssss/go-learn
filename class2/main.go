package main

import "fmt"
func getBonusMultiplier(level string) float64{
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
func getEncourageLevel(totalHours int) string{
	if totalHours > 40 {
		return "A"
	} else if totalHours > 30 {
		return "B"
	} else if totalHours > 20 {
		return "C"
	} else {
		return "D"
	}
}
func calculateTotalCost(costs ...float64) float64{
	total := 0.0
	for _, c := range costs {
		total += c
	}
	return total
}
func printReport(name string, totalHours int, finalSalary float64){
	res:=getEncourageLevel(totalHours)
	level:=getBonusMultiplier(res)
	fmt.Printf("员工: %s, 总工时: %d 小时, 最终薪资: %.2f 元, 激励等级: %s\n", name, totalHours, finalSalary*level, res)
}
func main() {
	defer println("系统运行结束")

	workHours := []int{8, 10, 9, 7, 8}
	totalHours := 0
	for i, h := range workHours {
		totalHours += h
		if h > 8 {
			fmt.Printf("提示：第 %d 天加班了，工作时长: %d 小时\n", i+1, h)
		}
	}

	printReport("张三", totalHours, 10000.0)
	companyCost := calculateTotalCost(10000.0, 8500.0, 12000.5)
	fmt.Printf("公司本周总人力成本: %.2f 元\n", companyCost)
}