package main

import "fmt"

// 函数类型
type Op func(int, int) int //创建一个函数类型

func clac(a, b int, op Op) int {
	return op(a, b)
}

// func main() {
// 	sum := clac(3, 4, func(a, b int) int { return a + b })
// 	fmt.Println(sum)
// }
