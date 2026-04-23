// Phase 7, Hands-on Challenge: Plugin System
//
// Demonstrates practical interface usage: a notification system
// where different "notifiers" (Email, SMS, Slack) all satisfy the
// same interface.
//
// Run:  go run 03_plugin_system.go

package main

import (
	"fmt"
	"strings"
	"time"
)

// ── Core interface ──
type Notifier interface {
	Notify(subject, message string) error
	Name() string
}

// ── Logger interface (additional capability) ──
type Logger interface {
	Log(entry string)
}

// ── Email notifier ──
type EmailNotifier struct {
	From    string
	To      string
	history []string
}

func (e *EmailNotifier) Notify(subject, message string) error {
	entry := fmt.Sprintf("[EMAIL] From: %s, To: %s | %s: %s", e.From, e.To, subject, message)
	e.history = append(e.history, entry)
	fmt.Println(" ", entry)
	return nil
}

func (e *EmailNotifier) Name() string { return "Email" }

func (e *EmailNotifier) Log(entry string) {
	fmt.Printf("  [EMAIL-LOG] %s\n", entry)
}

// ── SMS notifier ──
type SMSNotifier struct {
	Phone   string
	history []string
}

func (s *SMSNotifier) Notify(subject, message string) error {
	if len(message) > 160 {
		message = message[:157] + "..."
	}
	entry := fmt.Sprintf("[SMS] To: %s | %s", s.Phone, message)
	s.history = append(s.history, entry)
	fmt.Println(" ", entry)
	return nil
}

func (s *SMSNotifier) Name() string { return "SMS" }

// ── Slack notifier ──
type SlackNotifier struct {
	Channel string
	Webhook string
}

func (sl *SlackNotifier) Notify(subject, message string) error {
	entry := fmt.Sprintf("[SLACK] #%s | *%s*: %s", sl.Channel, subject, message)
	fmt.Println(" ", entry)
	return nil
}

func (sl *SlackNotifier) Name() string { return "Slack" }

func (sl *SlackNotifier) Log(entry string) {
	fmt.Printf("  [SLACK-LOG] %s\n", entry)
}

// ── Notification service ──
type NotificationService struct {
	notifiers []Notifier
}

func NewNotificationService(notifiers ...Notifier) *NotificationService {
	return &NotificationService{notifiers: notifiers}
}

func (ns *NotificationService) SendAll(subject, message string) {
	fmt.Printf("Sending to %d notifiers:\n", len(ns.notifiers))
	for _, n := range ns.notifiers {
		if err := n.Notify(subject, message); err != nil {
			fmt.Printf("  Error with %s: %v\n", n.Name(), err)
		}
	}
}

func (ns *NotificationService) LogAll(message string) {
	timestamp := time.Now().Format("15:04:05")
	for _, n := range ns.notifiers {
		if logger, ok := n.(Logger); ok {
			logger.Log(fmt.Sprintf("[%s] %s", timestamp, message))
		}
	}
}

func (ns *NotificationService) ListNotifiers() string {
	names := make([]string, len(ns.notifiers))
	for i, n := range ns.notifiers {
		names[i] = n.Name()
	}
	return strings.Join(names, ", ")
}

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║     Plugin Notification System       ║")
	fmt.Println("╚══════════════════════════════════════╝")

	email := &EmailNotifier{From: "system@app.com", To: "user@app.com"}
	sms := &SMSNotifier{Phone: "+1-555-0123"}
	slack := &SlackNotifier{Channel: "alerts", Webhook: "https://hooks.slack.com/xxx"}

	service := NewNotificationService(email, sms, slack)
	fmt.Println("Registered:", service.ListNotifiers())

	fmt.Println("\n--- Alert 1: Server Down ---")
	service.SendAll("Server Down", "Production server is not responding!")

	fmt.Println("\n--- Alert 2: Deploy Complete ---")
	service.SendAll("Deploy Complete", "Version 2.1.0 deployed successfully.")

	fmt.Println("\n--- Logging (only notifiers that implement Logger) ---")
	service.LogAll("Health check completed")

	// ── Checking interface satisfaction at compile time ──
	fmt.Println("\n--- Interface Checks ---")
	var _ Notifier = (*EmailNotifier)(nil)
	var _ Notifier = (*SMSNotifier)(nil)
	var _ Notifier = (*SlackNotifier)(nil)
	var _ Logger = (*EmailNotifier)(nil)
	var _ Logger = (*SlackNotifier)(nil)
	fmt.Println("All interface checks passed at compile time!")
}
