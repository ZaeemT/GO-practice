package main

import "fmt"

type User struct {
	ID       int    `json:"id"` // Struct tags for JSON serialization
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
}

// SLICES (dynamic arrays)
func slicesExample() {
	// Declaration and initialization
	var users []User // nil slice
	
	// Make slice with capacity (like Array(5) but dynamic)
	numbers := make([]int, 0, 5)
	
	// Literal initialization
	fruits := []string{"apple", "banana", "orange"}
	
	// Append (similar to push in JS)
	fruits = append(fruits, "grape")
	
	// Slicing (like array slicing in Python)
	firstTwo := fruits[0:2]
	
	fmt.Println(users, numbers, fruits, firstTwo)
}

func main() {
	slicesExample()
}