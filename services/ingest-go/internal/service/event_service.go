package service

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/model"
)

var ErrValidation = errors.New("validation error")

type EventRepository interface {
	Save(ctx context.Context, event model.Securityevent) error
}

type EventService struct {
	repo EventRepository
	now  func() time.Time
}

func NewEventService(repo EventRepository) *EventService {
	return &EventService{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *EventService) Ingest(ctx context.Context, req model.IngestEventRequest) (model.Securityevent, error) {
	eventType := strings.TrimSpace(req.EventType)
	if _, ok := model.Allowedtypes[eventType]; !ok {
		return model.Securityevent{}, fmt.Errorf("%w: unsupported event_type", ErrValidation)
	}

	username := strings.TrimSpace(req.Username)
	if len(username) == 0 || len(username) > 128 {
		return model.Securityevent{}, fmt.Errorf("%w: username must be 1 to 128 characters", ErrValidation)
	}

	ip, err := netip.ParseAddr(strings.TrimSpace(req.Sourceip))
	if err != nil {
		return model.Securityevent{}, fmt.Errorf("%w: source_ip must be a valid IPv4 or IPv6 address", ErrValidation)
	}

	occurredAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.Timestamp))
	if err != nil {
		return model.Securityevent{}, fmt.Errorf("%w: timestamp must be valid RFC3339", ErrValidation)
	}
	if occurredAt.After(s.now().Add(5 * time.Minute)) {
		return model.Securityevent{}, fmt.Errorf("%w: timestamp cannot be more than 5 minutes in the future", ErrValidation)
	}

	event := model.Securityevent{
		Eventid:    uuid.NewString(),
		EventType:  eventType,
		Username:   username,
		Sourceip:   ip.String(),
		OccurredAt: occurredAt.UTC(),
		Metadata:   req.Metadata,
	}

	if err := s.repo.Save(ctx, event); err != nil {
		return model.Securityevent{}, fmt.Errorf("save event: %w", err)
	}

	return event, nil
}