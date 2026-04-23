// Capstone Project 5: Log Analyzer
//
// Analyzes log files using concurrent pipelines.
// Demonstrates: file I/O, goroutines, channels, pipelines, regex, reporting.
//
// Run:  go run main.go

package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type LogEntry struct {
	Timestamp string
	Level     string
	Source    string
	Message   string
	Raw       string
}

type AnalysisResult struct {
	TotalLines    int
	ByLevel       map[string]int
	BySource      map[string]int
	ErrorMessages []string
	TopErrors     []ErrorCount
	TimeRange     string
	Duration      time.Duration
}

type ErrorCount struct {
	Message string
	Count   int
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║      Concurrent Log Analyzer         ║")
	fmt.Println("╚══════════════════════════════════════╝")

	// Generate sample log file
	logFile := "/tmp/app.log"
	generateSampleLog(logFile)
	defer os.Remove(logFile)

	fmt.Printf("\nAnalyzing %s...\n", logFile)
	start := time.Now()

	// Pipeline: Read -> Parse -> Analyze
	lines := readLines(logFile)
	entries := parseEntries(lines)
	result := analyze(entries)
	result.Duration = time.Since(start)

	printReport(result)
}

func generateSampleLog(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer file.Close()

	sources := []string{"auth", "api", "db", "cache", "worker"}
	messages := map[string][]string{
		"INFO":  {"Request processed", "User logged in", "Cache hit", "Job completed", "Health check OK"},
		"WARN":  {"Slow query detected", "Cache miss", "Rate limit approaching", "Disk usage high"},
		"ERROR": {"Connection refused", "Timeout exceeded", "Invalid token", "Database error", "Out of memory"},
		"DEBUG": {"Query executed", "Cache key set", "Worker started", "Goroutine spawned"},
	}

	w := bufio.NewWriter(file)
	baseTime := time.Date(2026, 4, 10, 8, 0, 0, 0, time.Local)

	for i := 0; i < 1000; i++ {
		t := baseTime.Add(time.Duration(i) * time.Second)

		levelIdx := i % 10
		var level string
		switch {
		case levelIdx < 4:
			level = "INFO"
		case levelIdx < 6:
			level = "DEBUG"
		case levelIdx < 8:
			level = "WARN"
		default:
			level = "ERROR"
		}

		src := sources[i%len(sources)]
		msgs := messages[level]
		msg := msgs[i%len(msgs)]

		fmt.Fprintf(w, "%s [%s] [%s] %s (request_id=%d)\n",
			t.Format("2006-01-02 15:04:05"),
			level, src, msg, 1000+i)
	}
	w.Flush()
	fmt.Printf("Generated %d log lines\n", 1000)
}

// Stage 1: Read lines from file (producer)
func readLines(filename string) <-chan string {
	out := make(chan string, 100)
	go func() {
		defer close(out)
		file, err := os.Open(filename)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			out <- scanner.Text()
		}
	}()
	return out
}

// Stage 2: Parse log entries (multiple workers)
func parseEntries(lines <-chan string) <-chan LogEntry {
	out := make(chan LogEntry, 100)
	pattern := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(\w+)\] \[(\w+)\] (.+)$`)

	var wg sync.WaitGroup
	numWorkers := 4
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for line := range lines {
				matches := pattern.FindStringSubmatch(line)
				if len(matches) == 5 {
					out <- LogEntry{
						Timestamp: matches[1],
						Level:     matches[2],
						Source:    matches[3],
						Message:   matches[4],
						Raw:       line,
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// Stage 3: Analyze (consumer)
func analyze(entries <-chan LogEntry) AnalysisResult {
	result := AnalysisResult{
		ByLevel:  make(map[string]int),
		BySource: make(map[string]int),
	}

	errorMsgs := make(map[string]int)
	var firstTime, lastTime string

	for entry := range entries {
		result.TotalLines++
		result.ByLevel[entry.Level]++
		result.BySource[entry.Source]++

		if firstTime == "" || entry.Timestamp < firstTime {
			firstTime = entry.Timestamp
		}
		if entry.Timestamp > lastTime {
			lastTime = entry.Timestamp
		}

		if entry.Level == "ERROR" {
			// Extract message without request_id
			msg := entry.Message
			if idx := strings.LastIndex(msg, " (request_id="); idx != -1 {
				msg = msg[:idx]
			}
			errorMsgs[msg]++
			if len(result.ErrorMessages) < 5 {
				result.ErrorMessages = append(result.ErrorMessages, entry.Raw)
			}
		}
	}

	result.TimeRange = fmt.Sprintf("%s to %s", firstTime, lastTime)

	// Sort errors by count
	for msg, count := range errorMsgs {
		result.TopErrors = append(result.TopErrors, ErrorCount{msg, count})
	}
	sort.Slice(result.TopErrors, func(i, j int) bool {
		return result.TopErrors[i].Count > result.TopErrors[j].Count
	})

	return result
}

func printReport(r AnalysisResult) {
	fmt.Println("\n╔══════════════════════════════════════╗")
	fmt.Println("║         Analysis Report              ║")
	fmt.Println("╚══════════════════════════════════════╝")

	fmt.Printf("\n  Total log entries: %d\n", r.TotalLines)
	fmt.Printf("  Time range: %s\n", r.TimeRange)
	fmt.Printf("  Analysis time: %v\n", r.Duration)

	fmt.Println("\n  --- By Level ---")
	levels := []string{"INFO", "DEBUG", "WARN", "ERROR"}
	for _, level := range levels {
		count := r.ByLevel[level]
		pct := float64(count) / float64(r.TotalLines) * 100
		bar := strings.Repeat("█", int(pct/2))
		fmt.Printf("  %-7s %4d (%5.1f%%) %s\n", level, count, pct, bar)
	}

	fmt.Println("\n  --- By Source ---")
	type sourceCount struct {
		name  string
		count int
	}
	var sources []sourceCount
	for name, count := range r.BySource {
		sources = append(sources, sourceCount{name, count})
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].count > sources[j].count })
	for _, s := range sources {
		pct := float64(s.count) / float64(r.TotalLines) * 100
		fmt.Printf("  %-10s %4d (%5.1f%%)\n", s.name, s.count, pct)
	}

	fmt.Println("\n  --- Top Errors ---")
	for i, e := range r.TopErrors {
		if i >= 5 {
			break
		}
		fmt.Printf("  [%d] %s (x%d)\n", i+1, e.Message, e.Count)
	}

	fmt.Println("\n  --- Sample Error Lines ---")
	for i, line := range r.ErrorMessages {
		if i >= 3 {
			break
		}
		fmt.Printf("  %s\n", line)
	}
}
