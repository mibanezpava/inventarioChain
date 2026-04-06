package asset

import (
	"context"

	"github.com/google/uuid"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type GetAssetUseCase struct {
	assetRepo repository.AssetRepository
}

func NewGetAssetUseCase(assetRepo repository.AssetRepository) *GetAssetUseCase {
	return &GetAssetUseCase{
		assetRepo: assetRepo,
	}
}

func (uc *GetAssetUseCase) Execute(ctx context.Context, id uuid.UUID) (*entity.Asset, error) {
	asset, err := uc.assetRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.ErrAssetNotFound
	}
	return asset, nil
}
