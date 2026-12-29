package main

import "fmt"

func main() {
	name := "V"
	learnTime := 5.0
	done:=false
	if learnTime > 3 {
		done = true
	}
	fmt.Printf("Name: %v\n", name)
	fmt.Println("Duration of study", learnTime)
	fmt.Println("Have finished studying today?", done)
}
