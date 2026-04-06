package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type BatchRepository interface {
	Exists(ctx context.Context, batchID uuid.UUID) (bool, error)
	Create(ctx context.Context, batch *ProcessedBatch) error
}

type ProcessedBatch struct {
	BatchID    uuid.UUID
	DeviceID   uuid.UUID
	Processed  int
	Duplicates int
	CreatedAt  time.Time
	ExpiresAt  time.Time
}
