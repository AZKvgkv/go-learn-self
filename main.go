package main

import (
	"errors"
	"fmt"
)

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

	// Lesson 3: arrays, slices, and maps.
	numbers := [...]int{2, 7, 1, 8}
	fmt.Println("The sum of the elements:", sumAll(numbers[:]))

	array := []int{3, 1, 4, 1, 5, 9, 2, 6}
	max, ok := maxNum(array)
	if ok {
		fmt.Println("Max num:", max)
	} else {
		fmt.Println("The array is empty!")
	}

	counts := map[string]int{}
	counts["go"] = 1
	fmt.Println(counts["go"])

	lang := []string{"go", "rust", "zig", "go", "rust", "zig", "go", "zig", "zig", "rust", "zig", "go"}
	result := countWords(lang)
	fmt.Println(result)

	// Lesson 4: structs, methods, and embedding.
	s := Student{Name: "V", LearnTime: 0}
	fmt.Println("Student Name is:", s.Name)
	fmt.Println("Student learn time is:", s.LearnTime)

	s.LearnTime = 2.0
	fmt.Println("Student learn time is now:", s.LearnTime)
	fmt.Println("Is the student finished?", s.IsFinished())
	s.AddTime(2.0)
	fmt.Println("Student new learn time is:", s.LearnTime)
	fmt.Println("Is the student finished now?", s.IsFinished())

	fmt.Println("------------------------------------------------------")
	gs := GoStudent{Name: "V", LearnTime: 5.0, CurrentLesson: 3}
	gs.AddTime(2.0)
	gs.NextLesson()
	fmt.Println(gs.Name)
	fmt.Println(gs.LearnTime)
	fmt.Println(gs.IsFinished())
	fmt.Println(gs.CurrentLesson)

	// Lesson 5: interfaces and error handling.
	checkProgress(s)
	checkProgress(gs)
	mytask := Task{Title: "Did u study today?", Done: true}
	checkProgress(mytask)

	if res, err := divide(3.0, 5.0); err != nil {
		fmt.Println("Divide failed:", err)
	} else {
		fmt.Println("The divide result is:", res)
	}

	if res, err := divide(3.0, 0); err != nil {
		if errors.Is(err, ErrDivideByZero) {
			fmt.Println("Matched ErrDivideByZero!")
		} else {
			fmt.Println("Divide failed:", err)
		}
	} else {
		fmt.Println("The divide result is:", res)
	}
}

// --- Lesson 1 & 2 helpers ---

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

// --- Lesson 3 helpers ---

func sumAll(nums []int) int {
	sum := 0
	for _, v := range nums {
		sum += v
	}
	return sum
}

// maxNum returns (0, false) when nums is empty to distinguish it from a real max of 0.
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

func countWords(words []string) map[string]int {
	siteMap := make(map[string]int)
	for _, word := range words {
		// A missing key yields 0, so the first occurrence becomes 1.
		siteMap[word]++
	}
	return siteMap
}

// --- Lesson 4 types and methods ---

type Student struct {
	Name      string
	LearnTime float64
}

func (s Student) IsFinished() bool {
	return s.LearnTime > 3
}

// AddTime uses a pointer receiver so the change persists on the caller's Student.
func (s *Student) AddTime(hours float64) {
	s.LearnTime += hours
}

// GoStudent embeds Student to reuse its fields and methods via composition.
type GoStudent struct {
	Student
	CurrentLesson int
}

func (g *GoStudent) NextLesson() {
	g.CurrentLesson++
}

// --- Lesson 5 interfaces and errors ---

type Learner interface {
	IsFinished() bool
}

func checkProgress(l Learner) {
	fmt.Println("Finished?", l.IsFinished())
}

type Task struct {
	Title string
	Done  bool
}

func (t Task) IsFinished() bool {
	return t.Done
}

var ErrDivideByZero = errors.New("cannot divide by zero")

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide %v by %v: %w", a, b, ErrDivideByZero)
	}
	return a / b, nil
}
