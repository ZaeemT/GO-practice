package main

import (
	"fmt"
)

type User struct {
	ID       int    `json:"id"` // Struct tags for JSON serialization
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
}

func getUserInfo(id int) (User, bool) {
	// Simulate database lookup
	if id == 1 {
		return User{
			ID:       1,
			Name:     "John Doe",
			Email:    "john@example.com",
			IsActive: true,
		}, true
	}
	return User{}, false // Zero value and false
}

// Methods on structs (like class methods)
func (u User) GetDisplayName() string {
	return fmt.Sprintf("%s (%s)", u.Name, u.Email)
}

// Pointer receiver - can modify the struct
func (u *User) Activate() {
	u.IsActive = true
}

func main() {

	user, found := getUserInfo(0)
	if found {
		fmt.Printf("Found user: %s\n", user.GetDisplayName())
		user.Activate()

	}
}
