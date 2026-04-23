// Phase 6, Exercise 3: Struct Tags and JSON
//
// Struct tags are metadata strings attached to struct fields.
// The most common use: controlling JSON serialization.
//
// Tag format: `key:"value"` (backtick-quoted)
//
// JSON tags:
//   `json:"fieldName"`           -- custom JSON key name
//   `json:"fieldName,omitempty"` -- omit if zero value
//   `json:"-"`                   -- skip this field entirely
//
// Run:  go run 03_struct_tags.go

package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"-"`                  // never include in JSON
	Age       int    `json:"age,omitempty"`       // skip if 0
	Phone     string `json:"phone,omitempty"`     // skip if ""
	IsAdmin   bool   `json:"is_admin"`
}

type APIResponse struct {
	Status  string      `json:"status"`
	Code    int         `json:"code"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	// ── Struct to JSON (Marshal) ──
	fmt.Println("=== Struct to JSON (Marshal) ===")

	user := User{
		ID:        1,
		FirstName: "Alice",
		LastName:  "Smith",
		Email:     "alice@example.com",
		Password:  "secret123",
		Age:       30,
		IsAdmin:   true,
	}

	jsonBytes, err := json.Marshal(user)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Compact:", string(jsonBytes))

	// Pretty print with indent
	prettyJSON, _ := json.MarshalIndent(user, "", "  ")
	fmt.Println("\nPretty:\n" + string(prettyJSON))

	// omitempty example: Phone is empty, so omitted
	fmt.Println("\nNote: 'password' is excluded (-), 'phone' is omitted (empty)")

	// ── JSON to Struct (Unmarshal) ──
	fmt.Println("\n=== JSON to Struct (Unmarshal) ===")

	jsonStr := `{
		"id": 2,
		"first_name": "Bob",
		"last_name": "Jones",
		"email": "bob@example.com",
		"age": 25,
		"is_admin": false,
		"extra_field": "ignored"
	}`

	var user2 User
	err = json.Unmarshal([]byte(jsonStr), &user2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Parsed: %+v\n", user2)
	fmt.Println("Name:", user2.FirstName, user2.LastName)

	// ── Slice of structs ──
	fmt.Println("\n=== JSON Array ===")
	users := []User{
		{ID: 1, FirstName: "Alice", LastName: "A", Email: "a@a.com", Age: 30},
		{ID: 2, FirstName: "Bob", LastName: "B", Email: "b@b.com"},
		{ID: 3, FirstName: "Carol", LastName: "C", Email: "c@c.com", Age: 35, IsAdmin: true},
	}
	usersJSON, _ := json.MarshalIndent(users, "", "  ")
	fmt.Println(string(usersJSON))

	// ── Nested struct JSON ──
	fmt.Println("\n=== API Response ===")
	response := APIResponse{
		Status: "success",
		Code:   200,
		Data:   users,
	}
	respJSON, _ := json.MarshalIndent(response, "", "  ")
	fmt.Println(string(respJSON))

	// ── JSON to map (dynamic/unknown structure) ──
	fmt.Println("\n=== JSON to map (dynamic) ===")
	dynamicJSON := `{"name": "Go", "version": 1.24, "compiled": true}`
	var result map[string]interface{}
	json.Unmarshal([]byte(dynamicJSON), &result)
	for key, val := range result {
		fmt.Printf("  %s: %v (%T)\n", key, val, val)
	}
}
