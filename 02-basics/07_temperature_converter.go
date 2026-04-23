// Phase 2, Hands-on Challenge: Temperature Converter
//
// Converts between Celsius, Fahrenheit, and Kelvin.
// Demonstrates: variables, types, constants, operators, Printf formatting.
//
// Run:  go run 07_temperature_converter.go

//go:build ignore
package main

import "fmt"

const absoluteZeroC = -273.15

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║     Temperature Converter            ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// ── Celsius to Fahrenheit and Kelvin ──
	celsius := 100.0
	fahrenheit := (celsius * 9.0 / 5.0) + 32.0
	kelvin := celsius - absoluteZeroC

	fmt.Println("\n--- Celsius Conversions ---")
	fmt.Printf("%.2f°C = %.2f°F\n", celsius, fahrenheit)
	fmt.Printf("%.2f°C = %.2f K\n", celsius, kelvin)

	// ── Fahrenheit to Celsius and Kelvin ──
	fahr := 212.0
	toCelsius := (fahr - 32.0) * 5.0 / 9.0
	toKelvin := toCelsius - absoluteZeroC

	fmt.Println("\n--- Fahrenheit Conversions ---")
	fmt.Printf("%.2f°F = %.2f°C\n", fahr, toCelsius)
	fmt.Printf("%.2f°F = %.2f K\n", fahr, toKelvin)

	// ── Kelvin to Celsius and Fahrenheit ──
	kel := 0.0
	kelToCelsius := kel + absoluteZeroC
	kelToFahr := (kelToCelsius * 9.0 / 5.0) + 32.0

	fmt.Println("\n--- Kelvin Conversions ---")
	fmt.Printf("%.2f K = %.2f°C\n", kel, kelToCelsius)
	fmt.Printf("%.2f K = %.2f°F\n", kel, kelToFahr)

	// ── Conversion table ──
	fmt.Println("\n--- Conversion Table ---")
	fmt.Printf("%-12s %-12s %-12s\n", "Celsius", "Fahrenheit", "Kelvin")
	fmt.Println(strings_repeat("-", 36))
	for c := -40.0; c <= 100.0; c += 20.0 {
		f := (c * 9.0 / 5.0) + 32.0
		k := c - absoluteZeroC
		fmt.Printf("%-12.1f %-12.1f %-12.1f\n", c, f, k)
	}
}

func strings_repeat(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}
