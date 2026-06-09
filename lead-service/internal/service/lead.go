package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/damirtag/lead-service/internal/domain"
	"github.com/damirtag/lead-service/internal/espocrm"
)

type LeadService struct {
	espo              *espocrm.Client
	defaultAssignedID string
	log               *zap.Logger
}

func NewLeadService(espo *espocrm.Client, defaultAssignedID string, log *zap.Logger) *LeadService {
	return &LeadService{
		espo:              espo,
		defaultAssignedID: defaultAssignedID,
		log:               log,
	}
}

// HandleIncomingMessage creates a new Lead or updates the existing one.
func (s *LeadService) HandleIncomingMessage(ctx context.Context, msg domain.IncomingMessage) error {
	existing, err := s.espo.FindLeadByPhone(ctx, msg.PhoneNumber)
	if err != nil {
		s.log.Error("lead lookup failed", zap.String("phone", msg.PhoneNumber), zap.Error(err))
		return err
	}

	if existing != nil {
		s.log.Info("lead exists, updating",
			zap.String("id", existing.ID),
			zap.String("phone", msg.PhoneNumber),
		)
		return s.update(ctx, existing.ID, msg)
	}

	s.log.Info("no lead found, creating", zap.String("phone", msg.PhoneNumber))
	return s.create(ctx, msg)
}

func (s *LeadService) create(ctx context.Context, msg domain.IncomingMessage) error {
	req := espocrm.CreateRequest{
		PhoneNumber:    msg.PhoneNumber,
		CSource:        "WhatsApp",
		Status:         "New",
		Description:    "Lead created automatically from WhatsApp.",
		WhatsAppNumber: msg.PhoneNumber,
		WhatsAppChatID: msg.ChatID,
		FirstName:      msg.DisplayName,
		AssignedUserID: s.defaultAssignedID,
	}

	lead, err := s.espo.CreateLead(ctx, req)
	if err != nil {
		s.log.Error("lead creation failed", zap.String("phone", msg.PhoneNumber), zap.Error(err))
		return err
	}

	s.log.Info("lead created", zap.String("id", lead.ID), zap.String("phone", msg.PhoneNumber))
	return nil
}

func (s *LeadService) update(ctx context.Context, id string, msg domain.IncomingMessage) error {
	req := espocrm.UpdateRequest{
		LastMessage:     msg.Text,
		LastMessageDate: msg.Timestamp.UTC().Format(time.RFC3339),
	}

	if err := s.espo.UpdateLead(ctx, id, req); err != nil {
		s.log.Error("lead update failed", zap.String("id", id), zap.Error(err))
		return err
	}

	s.log.Info("lead updated", zap.String("id", id))
	return nil
}
