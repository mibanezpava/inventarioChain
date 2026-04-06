package scan

import (
	"context"

	"go.uber.org/zap"

	"sytek.api.inventarios/pkg/pagination"
	"sytek.api.inventarios/pkg/query"
	"sytek.api.inventarios/internal/domain/repository"
)

type ListScansQuery struct {
	Params query.QueryParams
}

type ListScansUseCase struct {
	scanRepo repository.ScanRepository
	logger   *zap.Logger
}

func NewListScansUseCase(scanRepo repository.ScanRepository, logger *zap.Logger) *ListScansUseCase {
	return &ListScansUseCase{
		scanRepo: scanRepo,
		logger:   logger,
	}
}

func (uc *ListScansUseCase) Execute(ctx context.Context, q ListScansQuery) (pagination.PaginatedResponse, error) {
	scans, total, err := uc.scanRepo.FindAll(ctx, q.Params)
	if err != nil {
		uc.logger.Error("failed to list scans", zap.Error(err))
		return pagination.PaginatedResponse{}, err
	}
	
	// Retornamos raw scans y el DTO se ocupa de la capa final HTTP
	return pagination.NewPaginatedResponse(scans, total, q.Params.Page, q.Params.Limit), nil
}
