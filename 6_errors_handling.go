package main

import "fmt"

// ERROR HANDLING (Go's unique approach)
// No try/catch - errors are values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil // nil means no error
}

func errorHandlingExample() {
	result, err := divide(10, 0)
	if err != nil {
		// handle error here explicitly
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Result: %.2f\n", result)
}

func main() {
	errorHandlingExample()
}
