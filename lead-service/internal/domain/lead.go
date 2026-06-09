package domain

import "time"

type Lead struct {
	ID             string
	PhoneNumber    string
	WhatsAppNumber string
	WhatsAppChatID string
	FirstName      string
}

type IncomingMessage struct {
	ChatID      string
	PhoneNumber string
	DisplayName string
	Text        string
	Timestamp   time.Time
}
