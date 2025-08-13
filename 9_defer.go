package main

import "fmt"

// 9. DEFER (cleanup mechanism)
func deferExample() {
	fmt.Println("Function start")

	// Defer executes when function returns (like finally)
	defer fmt.Println("This runs last")
	defer fmt.Println("This runs second to last")

	fmt.Println("Function middle")
	fmt.Println("Function end")
}

func main() {
	deferExample()
}
