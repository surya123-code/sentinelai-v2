package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/model"
)

type stubRepo struct {
	saved []model.Securityevent
}

func (s *stubRepo) Save(_ context.Context, event model.Securityevent) error {
	s.saved = append(s.saved, event)
	return nil
}

func TestEventService_Ingest(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	future := time.Now().UTC().Add(10 * time.Minute).Format(time.RFC3339)

	tests := []struct {
		name    string
		req     model.IngestEventRequest
		wantErr bool
	}{
		{
			name: "valid failed login event",
			req: model.IngestEventRequest{
				EventType: "login_failed",
				Username:  " alice ",
				Sourceip: "192.0.2.10",
				Timestamp: now,
			},
			wantErr: false,
		},
		{
			name: "unsupported event type",
			req: model.IngestEventRequest{
				EventType: "file_deleted",
				Username:  "alice",
				Sourceip:  "192.0.2.10",
				Timestamp: now,
			},
			wantErr: true,
		},
		{
			name: "invalid IP address",
			req: model.IngestEventRequest{
				EventType: "login_failed",
				Username:  "alice",
				Sourceip:  "999.999.1.1",
				Timestamp: now,
			},
			wantErr: true,
		},
		{
			name: "timestamp too far in future",
			req: model.IngestEventRequest{
				EventType: "login_failed",
				Username:  "alice",
				Sourceip:  "192.0.2.10",
				Timestamp: future,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubRepo{}
			svc := NewEventService(repo)

			got, err := svc.Ingest(context.Background(), tc.req)
			if tc.wantErr {
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("expected validation error, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Eventid == "" || got.Username != "alice" || len(repo.saved) != 1 {
				t.Fatalf("unexpected ingested event: %+v", got)
			}
		})
	}
}