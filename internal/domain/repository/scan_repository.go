package repository

import (
	"context"
	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/pkg/query"
	"time"

	"github.com/google/uuid"
)

type ScanRepository interface {
	Create(ctx context.Context, scan *entity.ScanEvent) error
	CreateBatch(ctx context.Context, scans []entity.ScanEvent) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.ScanEvent, error)
	FindAll(ctx context.Context, params query.QueryParams) ([]entity.ScanEvent, int64, error)
	FindByAsset(ctx context.Context, assetID uuid.UUID, params query.QueryParams) ([]entity.ScanEvent, int64, error)
	FindByDevice(ctx context.Context, deviceID uuid.UUID, params query.QueryParams) ([]entity.ScanEvent, int64, error)
	GetStats(ctx context.Context, params query.QueryParams) (*ScanStats, error)
}

type ScanStats struct {
	TotalScans    int64
	ByType        map[string]int64
	ByDevice      map[string]int64
	ByDay         []DailyStat
	UnknownTags   int64
}

type DailyStat struct {
	Date  time.Time
	Count int64
}
