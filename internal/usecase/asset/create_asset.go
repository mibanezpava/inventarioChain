package asset

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type CreateAssetCommand struct {
	Code        string
	Name        string
	Description string
	CategoryID  *uuid.UUID
	LocationID  *uuid.UUID
	EPC         string
	Barcode     string
	Metadata    map[string]interface{}
}

type CreateAssetUseCase struct {
	assetRepo repository.AssetRepository
	logger    *zap.Logger
}

func NewCreateAssetUseCase(assetRepo repository.AssetRepository, logger *zap.Logger) *CreateAssetUseCase {
	return &CreateAssetUseCase{
		assetRepo: assetRepo,
		logger:    logger,
	}
}

func (uc *CreateAssetUseCase) Execute(ctx context.Context, cmd CreateAssetCommand) (*entity.Asset, error) {
	// 1. Verificar EPC
	if cmd.EPC != "" {
		existing, err := uc.assetRepo.FindByEPC(ctx, cmd.EPC)
		if existing != nil {
			return nil, errors.ErrAssetEPCTaken
		}
		if err != nil && !errors.IsDomainError(err) {
			uc.logger.Error("Error checking EPC", zap.Error(err))
		}
	}

	// 2. Verificar Barcode
	if cmd.Barcode != "" {
		existing, err := uc.assetRepo.FindByBarcode(ctx, cmd.Barcode)
		if existing != nil {
			return nil, errors.ErrAssetBarcodeTaken
		}
		if err != nil && !errors.IsDomainError(err) {
			uc.logger.Error("Error checking Barcode", zap.Error(err))
		}
	}

	// 3. Crear asset
	asset := &entity.Asset{
		Code:        cmd.Code,
		Name:        cmd.Name,
		Description: cmd.Description,
		CategoryID:  cmd.CategoryID,
		LocationID:  cmd.LocationID,
		EPC:         cmd.EPC,
		Barcode:     cmd.Barcode,
		Metadata:    cmd.Metadata,
		Status:      entity.AssetStatusActive,
	}

	// 4. Persistir
	if err := uc.assetRepo.Create(ctx, asset); err != nil {
		uc.logger.Error("Failed to create asset", zap.Error(err))
		return nil, err
	}

	return asset, nil
}
