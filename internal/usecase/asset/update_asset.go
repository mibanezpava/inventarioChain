package asset

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type UpdateAssetCommand struct {
	ID          uuid.UUID
	Code        string
	Name        string
	Description string
	CategoryID  *uuid.UUID
	LocationID  *uuid.UUID
	EPC         string
	Barcode     string
	Metadata    map[string]interface{}
	Status      entity.AssetStatus
}

type UpdateAssetUseCase struct {
	assetRepo repository.AssetRepository
	logger    *zap.Logger
}

func NewUpdateAssetUseCase(assetRepo repository.AssetRepository, logger *zap.Logger) *UpdateAssetUseCase {
	return &UpdateAssetUseCase{
		assetRepo: assetRepo,
		logger:    logger,
	}
}

func (uc *UpdateAssetUseCase) Execute(ctx context.Context, cmd UpdateAssetCommand) (*entity.Asset, error) {
	asset, err := uc.assetRepo.FindByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}
	if asset == nil {
		return nil, errors.ErrAssetNotFound
	}

	// Validar unico EPC si cambió
	if cmd.EPC != "" && cmd.EPC != asset.EPC {
		existing, _ := uc.assetRepo.FindByEPC(ctx, cmd.EPC)
		if existing != nil && existing.ID != asset.ID {
			return nil, errors.ErrAssetEPCTaken
		}
	}

	// Validar unico Barcode si cambió
	if cmd.Barcode != "" && cmd.Barcode != asset.Barcode {
		existing, _ := uc.assetRepo.FindByBarcode(ctx, cmd.Barcode)
		if existing != nil && existing.ID != asset.ID {
			return nil, errors.ErrAssetBarcodeTaken
		}
	}

	asset.Code = cmd.Code
	asset.Name = cmd.Name
	asset.Description = cmd.Description
	asset.CategoryID = cmd.CategoryID
	asset.LocationID = cmd.LocationID
	asset.EPC = cmd.EPC
	asset.Barcode = cmd.Barcode
	asset.Metadata = cmd.Metadata
	asset.Status = cmd.Status

	if err := uc.assetRepo.Update(ctx, asset); err != nil {
		uc.logger.Error("Failed to update asset", zap.Error(err))
		return nil, err
	}

	return asset, nil
}
