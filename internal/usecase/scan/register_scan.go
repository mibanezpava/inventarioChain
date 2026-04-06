package scan

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/event"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type RegisterScanCommand struct {
	DeviceID  uuid.UUID
	Type      entity.ScanType
	EPC       string
	Barcode   string
	RSSI      float64
	Latitude  *float64
	Longitude *float64
	Timestamp time.Time
}

type RegisterScanResult struct {
	ScanID  uuid.UUID
	Status  entity.ScanStatus
	AssetID *uuid.UUID
}

type RegisterScanUseCase struct {
	scanRepo   repository.ScanRepository
	assetRepo  repository.AssetRepository
	deviceRepo repository.DeviceRepository
	publisher  event.EventPublisher
	logger     *zap.Logger
}

func NewRegisterScanUseCase(
	scanRepo repository.ScanRepository,
	assetRepo repository.AssetRepository,
	deviceRepo repository.DeviceRepository,
	publisher event.EventPublisher,
	logger *zap.Logger,
) *RegisterScanUseCase {
	return &RegisterScanUseCase{
		scanRepo:   scanRepo,
		assetRepo:  assetRepo,
		deviceRepo: deviceRepo,
		publisher:  publisher,
		logger:     logger,
	}
}

func (uc *RegisterScanUseCase) Execute(ctx context.Context, cmd RegisterScanCommand) (*RegisterScanResult, error) {
	// 1. Validar auth device activo
	device, err := uc.deviceRepo.FindByID(ctx, cmd.DeviceID)
	if err != nil {
		return nil, err
	}
	if device == nil {
		return nil, errors.ErrDeviceNotFound
	}
	if !device.IsActive {
		return nil, errors.ErrDeviceInactive
	}

	// 2. Buscar asset
	var assetID *uuid.UUID
	status := entity.ScanStatusUnknownTag

	if cmd.EPC != "" {
		asset, _ := uc.assetRepo.FindByEPC(ctx, cmd.EPC)
		if asset != nil {
			assetID = &asset.ID
			status = entity.ScanStatusProcessed
		}
	} else if cmd.Barcode != "" {
		asset, _ := uc.assetRepo.FindByBarcode(ctx, cmd.Barcode)
		if asset != nil {
			assetID = &asset.ID
			status = entity.ScanStatusProcessed
		}
	}

	// 3. Crear Scan Event
	scanEvent := &entity.ScanEvent{
		DeviceID:  cmd.DeviceID,
		AssetID:   assetID,
		Type:      cmd.Type,
		EPC:       cmd.EPC,
		Barcode:   cmd.Barcode,
		RSSI:      cmd.RSSI,
		Latitude:  cmd.Latitude,
		Longitude: cmd.Longitude,
		Status:    status,
		CreatedAt: cmd.Timestamp,
	}

	// 4. Persistir (ignorando duplicados exactos manejados por DB/Timescale si aplica logicamente o status duplicate)
	if err := uc.scanRepo.Create(ctx, scanEvent); err != nil {
		uc.logger.Error("failed to save scan event", zap.Error(err))
		return nil, err
	}

	// 5. Update last seen
	_ = uc.deviceRepo.UpdateLastSeen(ctx, cmd.DeviceID, cmd.Timestamp)

	// 6. Notify event for WebSockets
	// Se asume el trigger PG hace esto automaticamente basado en .sql, 
	// pero si el publisher es requerido:
	_ = uc.publisher.Publish(ctx, "scan_events", scanEvent)

	return &RegisterScanResult{
		ScanID:  scanEvent.ID,
		Status:  status,
		AssetID: assetID,
	}, nil
}
