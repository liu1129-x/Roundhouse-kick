package main

import "fmt"

func main5() {
	var n int
	fmt.Print("输入科目数量:")
	fmt.Scan(&n)
	fmt.Println()

	scores := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		var v float64
		fmt.Printf("第 %d 个分数:", i+1)
		fmt.Scan(&v)
		scores = append(scores, v)
	}

	//sum
	sum := 0.0
	for _, s := range scores {
		sum += s
	}

	fmt.Println()
	avg := sum / float64(len(scores))
	fmt.Printf("你输入的分数为: %v \n", scores)
	fmt.Printf("总分: %.1f \n", sum)
	fmt.Printf("平均分: %.1f \n", avg)
}
