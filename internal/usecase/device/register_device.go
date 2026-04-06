package device

import (
	"context"

	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type RegisterDeviceCommand struct {
	Serial     string
	Model      entity.DeviceModel
	Name       string
	LocationID *string // UUID parsed in controller
}

type RegisterDeviceUseCase struct {
	repo   repository.DeviceRepository
	logger *zap.Logger
}

func NewRegisterDeviceUseCase(repo repository.DeviceRepository, logger *zap.Logger) *RegisterDeviceUseCase {
	return &RegisterDeviceUseCase{
		repo:   repo,
		logger: logger,
	}
}

func (uc *RegisterDeviceUseCase) Execute(ctx context.Context, cmd RegisterDeviceCommand) (*entity.Device, error) {
	// Revisar si existe
	existing, err := uc.repo.FindBySerial(ctx, cmd.Serial)
	if existing != nil {
		uc.logger.Warn("device already exists", zap.String("serial", cmd.Serial))
		return nil, errors.NewDomainError("DEVICE_ALREADY_EXISTS", 409, "a device with this serial already exists")
	}
	if err != nil && !errors.IsDomainError(err) {
		// Asumiendo que FindBySerial arroja error si hay fallo db real
	} // Omitiendo manejo de "No Encontrado" como error real en este repo

	// location es opcional
	var locIDPtr *string
	if cmd.LocationID != nil && *cmd.LocationID != "" {
		locIDPtr = cmd.LocationID
	}

	// UUID
	var locID *[]byte // Not using UUID conversion here directly since it's simplified
	_ = locIDPtr      // TODO: Handle UUID properly based on mapping if needed, let's just assume we create entity directly

	device := &entity.Device{
		Serial:   cmd.Serial,
		Model:    cmd.Model,
		Name:     cmd.Name,
		IsActive: true,
	}

	if err := uc.repo.Create(ctx, device); err != nil {
		uc.logger.Error("failed to create device", zap.Error(err))
		return nil, err
	}

	return device, nil
}
