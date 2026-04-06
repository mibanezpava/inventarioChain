package scan

import (
	"context"

	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/query"
)

type GetScanStatsQuery struct {
	Params query.QueryParams
}

type GetScanStatsUseCase struct {
	scanRepo repository.ScanRepository
	logger   *zap.Logger
}

func NewGetScanStatsUseCase(scanRepo repository.ScanRepository, logger *zap.Logger) *GetScanStatsUseCase {
	return &GetScanStatsUseCase{
		scanRepo: scanRepo,
		logger:   logger,
	}
}

func (uc *GetScanStatsUseCase) Execute(ctx context.Context, q GetScanStatsQuery) (*repository.ScanStats, error) {
	stats, err := uc.scanRepo.GetStats(ctx, q.Params)
	if err != nil {
		uc.logger.Error("Failed to get scan stats", zap.Error(err))
		return nil, err
	}
	return stats, nil
}
