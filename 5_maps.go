package main

import "fmt"

// MAPS (like objects/dictionaries)
func mapsExample() {
	// Make a map
	userRoles := make(map[int]string)
	userRoles[1] = "admin"
	userRoles[2] = "user"
	
	// Literal initialization
	permissions := map[string]bool{		// map[keyType]valueType
		"read":  true,
		"write": false,
		"admin": false,
	}
	
	// Check if key exists
	role, exists := userRoles[1]
	fmt.Println("Role:", role, "Exists:", exists)
	
	// Delete
	delete(userRoles, 2)
	
	fmt.Println(permissions, userRoles)
}

func main() {
	mapsExample()
}

