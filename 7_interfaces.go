package main

import "fmt"

// INTERFACES (like TypeScript interfaces but for behavior)
type Notifier interface {
	SendNotification(message string) error
}

type EmailNotifier struct {
	SMTPHost string
}

func (e EmailNotifier) SendNotification(message string) error {
	// Implementation would send email
	fmt.Printf("Sending email: %s via %s\n", message, e.SMTPHost)
	return nil
}

func main() {
	// Interface example
	var notifier Notifier = EmailNotifier{SMTPHost: "smtp.gmail.com"}
	notifier.SendNotification("Welcome!")
}
