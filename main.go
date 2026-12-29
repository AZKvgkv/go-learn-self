package main

import "fmt"

func main() {
	name := "V"
	var learnTime float64
	var done bool
	learnTime = 5.0
	fmt.Printf("Hello %v\n", name)
	if learnTime > 3 {
		done = true
		fmt.Println("Done?", done)
	}
}
