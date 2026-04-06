package asset

import (
	"context"

	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/pagination"
	"sytek.api.inventarios/pkg/query"
)

type ListAssetsQuery struct {
	Params query.QueryParams
}

type ListAssetsUseCase struct {
	assetRepo repository.AssetRepository
	logger    *zap.Logger
}

func NewListAssetsUseCase(assetRepo repository.AssetRepository, logger *zap.Logger) *ListAssetsUseCase {
	return &ListAssetsUseCase{
		assetRepo: assetRepo,
		logger:    logger,
	}
}

func (uc *ListAssetsUseCase) Execute(ctx context.Context, q ListAssetsQuery) (pagination.PaginatedResponse, error) {
	assets, total, err := uc.assetRepo.FindAll(ctx, q.Params)
	if err != nil {
		uc.logger.Error("Failed to list assets", zap.Error(err))
		return pagination.PaginatedResponse{}, err
	}

	return pagination.NewPaginatedResponse(assets, total, q.Params.Page, q.Params.Limit), nil
}
