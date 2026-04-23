// Phase 11, Exercise 3: Working with CSV
//
// encoding/csv provides CSV reading and writing.
//
// Run:  go run 03_csv.go

package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Student struct {
	Name   string
	Grade  int
	Score  float64
}

func main() {
	// ── Write CSV ──
	fmt.Println("=== Write CSV ===")
	csvFile := "/tmp/students.csv"
	file, err := os.Create(csvFile)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	writer := csv.NewWriter(file)
	records := [][]string{
		{"Name", "Grade", "Score"},
		{"Alice", "10", "95.5"},
		{"Bob", "11", "88.0"},
		{"Carol", "10", "92.3"},
		{"Dave", "12", "78.9"},
		{"Eve", "11", "96.1"},
	}
	writer.WriteAll(records)
	file.Close()
	fmt.Println("CSV written to", csvFile)

	// ── Read CSV ──
	fmt.Println("\n=== Read CSV ===")
	file, _ = os.Open(csvFile)
	defer file.Close()

	reader := csv.NewReader(file)
	allRecords, _ := reader.ReadAll()

	fmt.Printf("%-10s %-8s %-8s\n", "Name", "Grade", "Score")
	fmt.Println(strings.Repeat("-", 28))
	for i, row := range allRecords {
		if i == 0 {
			continue // skip header
		}
		fmt.Printf("%-10s %-8s %-8s\n", row[0], row[1], row[2])
	}

	// ── Parse into structs ──
	fmt.Println("\n=== Parsed Structs ===")
	students := parseCSV(allRecords[1:]) // skip header
	for _, s := range students {
		fmt.Printf("  %s (Grade %d): %.1f\n", s.Name, s.Grade, s.Score)
	}

	// Calculate average
	total := 0.0
	for _, s := range students {
		total += s.Score
	}
	fmt.Printf("\nAverage score: %.2f\n", total/float64(len(students)))

	os.Remove(csvFile)
}

func parseCSV(records [][]string) []Student {
	students := make([]Student, 0, len(records))
	for _, row := range records {
		grade, _ := strconv.Atoi(row[1])
		score, _ := strconv.ParseFloat(row[2], 64)
		students = append(students, Student{
			Name:  row[0],
			Grade: grade,
			Score: score,
		})
	}
	return students
}
