// Phase 11, Exercise 2: Working with JSON
//
// encoding/json: Marshal (struct->JSON), Unmarshal (JSON->struct)
//
// Run:  go run 02_json.go

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	AppName  string   `json:"app_name"`
	Version  string   `json:"version"`
	Port     int      `json:"port"`
	Debug    bool     `json:"debug"`
	Features []string `json:"features"`
	Database DBConfig `json:"database"`
}

type DBConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password,omitempty"`
}

func main() {
	// ── Create struct and marshal to JSON ──
	fmt.Println("=== Marshal (Struct -> JSON) ===")
	config := Config{
		AppName: "GoLearner",
		Version: "1.0.0",
		Port:    8080,
		Debug:   true,
		Features: []string{"auth", "api", "websocket"},
		Database: DBConfig{
			Host: "localhost",
			Port: 5432,
			Name: "myapp",
			User: "admin",
		},
	}

	jsonData, _ := json.MarshalIndent(config, "", "  ")
	fmt.Println(string(jsonData))

	// ── Write JSON to file ──
	fmt.Println("\n=== Write JSON File ===")
	configFile := "/tmp/config.json"
	err := os.WriteFile(configFile, jsonData, 0644)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Saved to", configFile)

	// ── Read JSON from file ──
	fmt.Println("\n=== Read JSON File ===")
	fileData, _ := os.ReadFile(configFile)
	var loaded Config
	json.Unmarshal(fileData, &loaded)
	fmt.Printf("App: %s v%s on port %d\n", loaded.AppName, loaded.Version, loaded.Port)
	fmt.Printf("DB: %s@%s:%d/%s\n", loaded.Database.User, loaded.Database.Host, loaded.Database.Port, loaded.Database.Name)
	fmt.Printf("Features: %v\n", loaded.Features)

	// ── Dynamic JSON (map) ──
	fmt.Println("\n=== Dynamic JSON (map[string]interface{}) ===")
	dynamicJSON := `{
		"name": "Alice",
		"age": 30,
		"hobbies": ["reading", "coding"],
		"address": {"city": "Portland", "state": "OR"}
	}`

	var result map[string]interface{}
	json.Unmarshal([]byte(dynamicJSON), &result)

	fmt.Println("Name:", result["name"])
	fmt.Println("Age:", result["age"])
	fmt.Println("Hobbies:", result["hobbies"])

	address := result["address"].(map[string]interface{})
	fmt.Println("City:", address["city"])

	// ── JSON array ──
	fmt.Println("\n=== JSON Array ===")
	type Product struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
		InStock bool  `json:"in_stock"`
	}

	products := []Product{
		{"Laptop", 999.99, true},
		{"Mouse", 29.99, true},
		{"Monitor", 499.99, false},
	}

	prodJSON, _ := json.MarshalIndent(products, "", "  ")
	fmt.Println(string(prodJSON))

	// Unmarshal back
	var decoded []Product
	json.Unmarshal(prodJSON, &decoded)
	for _, p := range decoded {
		status := "available"
		if !p.InStock {
			status = "out of stock"
		}
		fmt.Printf("  %s: $%.2f (%s)\n", p.Name, p.Price, status)
	}

	// ── Streaming JSON with Encoder/Decoder ──
	fmt.Println("\n=== JSON Encoder (streaming) ===")
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.Encode(map[string]interface{}{
		"message": "Written directly to stdout",
		"status":  "ok",
	})

	os.Remove(configFile)
}
