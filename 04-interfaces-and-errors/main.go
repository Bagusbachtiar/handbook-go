package main

import (
	"errors"
	"fmt"
)

// 1. Sentinel Error
var ErrEmptyMessage = errors.New("message cannot be empty")

// 2. Interface (the contract) 
type Notifier interface {
	Send(message string) error
}

// 3. Struct 1: WhatsApp
type WhatsApp struct {
	Phone string
}

// Attach Send(message string) error to *WhatsApp:
// - If message == "", return ErrEmptyMessage
// - Otherwise print: "WhatsApp to <Phone>: <message>" and return nil
func (w *WhatsApp) Send(message string) error {
	// Write your logic here!
	return nil
}

// 4. Struct 2: Email
type Email struct {
	Address string
}

// Attach Send(message string) error to *Email:
// - If message == "", return ErrEmptyMessage
// - Otherwise print: "Email to <Address>: <message>" and return nil
func (e *Email) Send(message string) error {
	// Write your logic here!
	return nil
}

// 5. Shared Service Function accepting the Notifier interface
func NotifyUser(n Notifier, msg string) {
	if err := n.Send(msg); err != nil {
		if errors.Is(err, ErrEmptyMessage) {
			fmt.Println("Blocked: cannot send an empty notification!")
			return
		}
		fmt.Println("Unexpected error:", err)
	}
}

func main() {
	wa := &WhatsApp{Phone: "+628123456789"}
	mail := &Email{Address: "bagus@example.com"}

	NotifyUser(wa, "Your interview is confirmed!")
	NotifyUser(wa, "") // Should trigger ErrEmptyMessage
	NotifyUser(mail, "Welcome to the team!")
}
