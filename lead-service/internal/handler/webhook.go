package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/damirtag/lead-service/internal/domain"
	"github.com/damirtag/lead-service/internal/evolution"
	"github.com/damirtag/lead-service/internal/service"
)

type WhatsAppWebhook struct {
	svc *service.LeadService
	log *zap.Logger
}

func NewWhatsAppWebhook(svc *service.LeadService, log *zap.Logger) *WhatsAppWebhook {
	return &WhatsAppWebhook{svc: svc, log: log}
}

func (h *WhatsAppWebhook) Handle(c *gin.Context) {
	var payload evolution.WebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		h.log.Warn("malformed webhook payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	h.log.Info("webhook received",
		zap.String("event", payload.Event),
		zap.String("instance", payload.Instance),
	)

	if !payload.IsIncomingMessage() || !payload.IsIndividualChat() {
		c.Status(http.StatusNoContent)
		return
	}

	phone, err := payload.ParsePhone()
	if err != nil {
		h.log.Warn("cannot parse phone from jid", zap.Error(err))
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid sender"})
		return
	}

	msg := domain.IncomingMessage{
		ChatID:      payload.Data.Key.RemoteJid,
		PhoneNumber: phone,
		DisplayName: payload.Data.PushName,
		Text:        payload.ParseText(),
		Timestamp:   payload.ParseTimestamp(),
	}

	if err := h.svc.HandleIncomingMessage(c.Request.Context(), msg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
