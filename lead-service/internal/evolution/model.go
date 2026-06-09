package evolution

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// WebhookPayload is the top-level event sent by Evolution API.
type WebhookPayload struct {
	Event    string      `json:"event"`
	Instance string      `json:"instance"`
	Data     MessageData `json:"data"`
}

type MessageData struct {
	Key              MessageKey     `json:"key"`
	PushName         string         `json:"pushName"`
	Message          MessageContent `json:"message"`
	MessageTimestamp int64          `json:"messageTimestamp"`
}

type MessageKey struct {
	RemoteJid string `json:"remoteJid"`
	FromMe    bool   `json:"fromMe"`
	ID        string `json:"id"`
}

type MessageContent struct {
	Conversation        string               `json:"conversation"`
	ExtendedTextMessage *ExtendedTextMessage `json:"extendedTextMessage,omitempty"`
}

type ExtendedTextMessage struct {
	Text string `json:"text"`
}

// IsIncomingMessage reports whether the event is a new inbound user message.
func (p *WebhookPayload) IsIncomingMessage() bool {
	return p.Event == "messages.upsert" && !p.Data.Key.FromMe
}

// IsIndividualChat reports whether the message came from a 1-to-1 chat (not a group/broadcast).
func (p *WebhookPayload) IsIndividualChat() bool {
	return strings.HasSuffix(p.Data.Key.RemoteJid, "@s.whatsapp.net")
}

// ParsePhone extracts and normalises the sender's phone number to E.164.
func (p *WebhookPayload) ParsePhone() (string, error) {
	jid := p.Data.Key.RemoteJid
	at := strings.LastIndex(jid, "@")
	if at < 0 {
		return "", fmt.Errorf("invalid remoteJid: %s", jid)
	}
	return toE164(jid[:at]), nil
}

// ParseText returns the plain-text content of the message, or "" for non-text types.
func (p *WebhookPayload) ParseText() string {
	switch {
	case p.Data.Message.Conversation != "":
		return p.Data.Message.Conversation
	case p.Data.Message.ExtendedTextMessage != nil:
		return p.Data.Message.ExtendedTextMessage.Text
	default:
		return ""
	}
}

// ParseTimestamp converts the Unix message timestamp to time.Time.
func (p *WebhookPayload) ParseTimestamp() time.Time {
	return time.Unix(p.Data.MessageTimestamp, 0)
}

func toE164(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return "+" + b.String()
}
