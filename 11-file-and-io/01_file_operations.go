// Phase 11, Exercise 1: File Operations
//
// Go's os, io, and bufio packages handle file I/O.
//
// Run:  go run 01_file_operations.go

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	filename := "/tmp/go_demo.txt"

	// ── Write a file ──
	fmt.Println("=== Writing File ===")
	content := "Hello, Go File I/O!\nThis is line 2.\nThis is line 3.\nLine number four.\nFifth and final line."
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		fmt.Println("Error writing:", err)
		return
	}
	fmt.Println("Written to", filename)

	// ── Read entire file ──
	fmt.Println("\n=== Read Entire File (os.ReadFile) ===")
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error reading:", err)
		return
	}
	fmt.Println(string(data))

	// ── Read line by line (bufio.Scanner) ──
	fmt.Println("=== Read Line by Line (bufio.Scanner) ===")
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		fmt.Printf("  Line %d: %s\n", lineNum, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Scanner error:", err)
	}

	// ── Write with os.Create and bufio.Writer ──
	fmt.Println("\n=== Buffered Write ===")
	outFile, err := os.Create("/tmp/go_buffered.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer outFile.Close()

	writer := bufio.NewWriter(outFile)
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(writer, "Buffered line %d\n", i)
	}
	writer.Flush() // IMPORTANT: flush buffered data to file
	fmt.Println("Buffered write complete")

	// ── Append to file ──
	fmt.Println("\n=== Append to File ===")
	appendFile, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer appendFile.Close()

	appendFile.WriteString("\nAppended line!")
	fmt.Println("Appended to", filename)

	// ── File info (stat) ──
	fmt.Println("\n=== File Info ===")
	info, err := os.Stat(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Name: %s\n", info.Name())
	fmt.Printf("Size: %d bytes\n", info.Size())
	fmt.Printf("Mode: %s\n", info.Mode())
	fmt.Printf("Modified: %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	fmt.Printf("Is Dir: %t\n", info.IsDir())

	// ── Check if file exists ──
	fmt.Println("\n=== File Exists Check ===")
	if _, err := os.Stat("/tmp/nonexistent.txt"); os.IsNotExist(err) {
		fmt.Println("/tmp/nonexistent.txt does not exist")
	}
	if _, err := os.Stat(filename); err == nil {
		fmt.Println(filename, "exists")
	}

	// ── Copy file using io.Copy ──
	fmt.Println("\n=== Copy File ===")
	err = copyFile(filename, "/tmp/go_demo_copy.txt")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("File copied successfully")
	}

	// ── Read from strings.Reader (io.Reader interface) ──
	fmt.Println("\n=== io.Reader from String ===")
	reader := strings.NewReader("Data from a string reader")
	buf := make([]byte, 8)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			fmt.Printf("Read %d bytes: %q\n", n, buf[:n])
		}
		if err == io.EOF {
			break
		}
	}

	// Cleanup
	os.Remove("/tmp/go_demo.txt")
	os.Remove("/tmp/go_buffered.txt")
	os.Remove("/tmp/go_demo_copy.txt")
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
