package repository

import (
	"context"
	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/pkg/query"

	"github.com/google/uuid"
)

type AssetRepository interface {
	Create(ctx context.Context, asset *entity.Asset) error
	Update(ctx context.Context, asset *entity.Asset) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Asset, error)
	FindByEPC(ctx context.Context, epc string) (*entity.Asset, error)
	FindByBarcode(ctx context.Context, barcode string) (*entity.Asset, error)
	FindAll(ctx context.Context, params query.QueryParams) ([]entity.Asset, int64, error)
}
