package asset

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/repository"
)

type DeleteAssetUseCase struct {
	assetRepo repository.AssetRepository
	logger    *zap.Logger
}

func NewDeleteAssetUseCase(assetRepo repository.AssetRepository, logger *zap.Logger) *DeleteAssetUseCase {
	return &DeleteAssetUseCase{
		assetRepo: assetRepo,
		logger:    logger,
	}
}

func (uc *DeleteAssetUseCase) Execute(ctx context.Context, id uuid.UUID) error {
	if err := uc.assetRepo.Delete(ctx, id); err != nil {
		uc.logger.Error("Failed to delete asset", zap.Error(err))
		return err
	}
	return nil
}
