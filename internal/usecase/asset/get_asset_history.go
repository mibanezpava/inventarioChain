package asset

import (
	"context"

	"github.com/google/uuid"

	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/pagination"
	"sytek.api.inventarios/pkg/query"
)

type GetAssetHistoryQuery struct {
	AssetID uuid.UUID
	Params  query.QueryParams
}

type GetAssetHistoryUseCase struct {
	scanRepo repository.ScanRepository
}

func NewGetAssetHistoryUseCase(scanRepo repository.ScanRepository) *GetAssetHistoryUseCase {
	return &GetAssetHistoryUseCase{
		scanRepo: scanRepo,
	}
}

func (uc *GetAssetHistoryUseCase) Execute(ctx context.Context, q GetAssetHistoryQuery) (pagination.PaginatedResponse, error) {
	scans, total, err := uc.scanRepo.FindByAsset(ctx, q.AssetID, q.Params)
	if err != nil {
		return pagination.PaginatedResponse{}, err
	}

	return pagination.NewPaginatedResponse(scans, total, q.Params.Page, q.Params.Limit), nil
}
