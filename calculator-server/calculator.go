package main

import (
	"fmt"
)

// Calculate 执行基本的算术运算
// 参数:
//   - a: 第一个操作数
//   - b: 第二个操作数
//   - operator: 运算符 (+, -, *, /)
// 返回:
//   - 格式化的计算结果字符串（如 "10.5 - 2 = 8.5"）
//   - 错误信息（如果有）
func Calculate(a, b float64, operator string) (string, error) {
	var result float64

	switch operator {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			return "", fmt.Errorf("division by zero")
		}
		result = a / b
	default:
		return "", fmt.Errorf("invalid operator: %s", operator)
	}

	return fmt.Sprintf("%.2f %s %.2f = %.2f", a, operator, b, result), nil
}
