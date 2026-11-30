package main

import "fmt"

func main4() {
	var n int
	fmt.Print("请输入科目个数：")
	fmt.Scan(&n)
	fmt.Println()

	sum := 0.0 // 累加器：一开始是 0
	for i := 0; i < n; i++ {
		var v float64
		fmt.Printf("第 %d 个分数：", i+1)
		fmt.Scan(&v)
		sum += v // 等价于 sum = sum + v
	}

	avg := sum / float64(n)
	fmt.Println()
	fmt.Printf("总分 = %.1f\n", sum)
	fmt.Printf("平均分 = %.1f\n", avg)
}
