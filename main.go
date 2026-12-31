package main

import "fmt"

func main() {
	// Lesson 1: variables and basic types.
	name := "V"
	learnTime := 5.0
	done := isFinished(learnTime)
	fmt.Printf("Name: %v\n", name)
	fmt.Println("Duration of study", learnTime)
	fmt.Println("Have finished studying today?", done)

	// Lesson 2: functions, if, and for.
	printSum(5)
	printSum(0)

	// Lesson 3: arrays and slices.
	numbers := [...]int{2, 7, 1, 8}
	fmt.Println("The sum of the elements: ", sumAll(numbers[:]))

	array := []int{3, 1, 4, 1, 5, 9, 2, 6}
	max, ok := maxNum(array)
	if ok {
		fmt.Println("Max num:", max)
	} else {
		fmt.Println("The array is empty!")
	}

	// Lesson 3: create a map and read one value.
	counts := map[string]int{}
	counts["go"] = 1
	fmt.Println(counts["go"])

	// Lesson 3: count how many times each word appears.
	lang := []string{"go", "rust", "zig", "go", "rust", "zig", "go", "zig", "zig", "rust", "zig", "go"}
	result := countWords(lang)
	fmt.Println(result)
}

// isFinished reports whether the study time is greater than 3 hours.
func isFinished(learnTime float64) bool {
	return learnTime > 3
}

// sumTo returns the sum of the integers from 1 to n.
func sumTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

// printSum prints the sum from 1 to n, or a message if n is less than 1.
func printSum(n int) {
	if n < 1 {
		fmt.Println("n must be greater than 0")
		return
	}
	fmt.Println("From 1 plus", n, "=", sumTo(n))
}

// sumAll returns the sum of every element in nums.
func sumAll(nums []int) int {
	sum := 0
	for _, v := range nums {
		sum += v
	}
	return sum
}

// maxNum returns the largest value in nums.
// The second result is false when nums is empty.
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

// countWords returns how many times each word appears in words.
func countWords(words []string) map[string]int {
	siteMap := make(map[string]int)
	for _, word := range words {
		// A missing key reads as 0, so the first visit becomes 1.
		siteMap[word]++
	}
	return siteMap
}
