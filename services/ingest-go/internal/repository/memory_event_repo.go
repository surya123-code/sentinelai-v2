package repository

import (
	"context"
	"sync"

	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/model"
)

type MemoryEventRepo struct {
	mu     sync.Mutex
	events []model.Securityevent
}

func NewMemoryEventRepo() *MemoryEventRepo {
	return &MemoryEventRepo{}
}

func (r *MemoryEventRepo) Save(_ context.Context, event model.Securityevent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
	return nil
}