package main

import (
	"fmt"
)

func variablesAndTypes() {
	// Explicit type declaration
	var name string = "John"
	var age int = 30

	// Type inference (similar to TypeScript)
	var city = "New York" // Go infers string

	// Short declaration (most common in functions)
	email := "john@example.com"
	isActive := true

	// Multiple declarations
	var (
		username string = "john_doe"
		userID   int    = 12345
	)

	fmt.Println(name, age, city, email, isActive, username, userID)
}

func main() {
	variablesAndTypes()
}
