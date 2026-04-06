package repository

import (
	"context"
	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/pkg/query"
	"time"

	"github.com/google/uuid"
)

type DeviceRepository interface {
	Create(ctx context.Context, device *entity.Device) error
	Update(ctx context.Context, device *entity.Device) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Device, error)
	FindBySerial(ctx context.Context, serial string) (*entity.Device, error)
	FindAll(ctx context.Context, params query.QueryParams) ([]entity.Device, int64, error)
	UpdateLastSeen(ctx context.Context, id uuid.UUID, at time.Time) error
}
