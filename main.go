package main

import "fmt"

func main() {
	name := "V"
	learnTime := 5.0
	done := isFinished(learnTime)
	fmt.Printf("Name: %v\n", name)
	fmt.Println("Duration of study", learnTime)
	fmt.Println("Have finished studying today?", done)

	printSum(5)
	printSum(0)
}

func isFinished(learnTime float64) bool {
	return learnTime > 3
}

func sumTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

func printSum(n int) {
	if n < 1 {
		fmt.Println("n must be greater than 0")
		return
	}
	fmt.Println("From 1 plus", n, "=", sumTo(n))
}

func sumAll(nums []int) int {
	sum := 0
	for _, v := range nums {
		sum += v
	}
	return sum
}

func maxNum(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	max := nums[0]
	for _, v := range nums[1:] {
		if v > max {
			max = v
		}
	}
	return max, true
}
