package device

import (
	"context"

	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/pagination"
	"sytek.api.inventarios/pkg/query"
)

type ListDevicesQuery struct {
	Params query.QueryParams
}

type ListDevicesUseCase struct {
	repo   repository.DeviceRepository
	logger *zap.Logger
}

func NewListDevicesUseCase(repo repository.DeviceRepository, logger *zap.Logger) *ListDevicesUseCase {
	return &ListDevicesUseCase{
		repo:   repo,
		logger: logger,
	}
}

func (uc *ListDevicesUseCase) Execute(ctx context.Context, q ListDevicesQuery) (pagination.PaginatedResponse, error) {
	devices, total, err := uc.repo.FindAll(ctx, q.Params)
	if err != nil {
		uc.logger.Error("failed to list devices", zap.Error(err))
		return pagination.PaginatedResponse{}, err
	}

	return pagination.NewPaginatedResponse(devices, total, q.Params.Page, q.Params.Limit), nil
}
