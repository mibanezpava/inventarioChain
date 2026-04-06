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

type BatchSyncCommand struct {
	DeviceID uuid.UUID
	BatchID  uuid.UUID
	Events   []BatchScanItem
}

type BatchScanItem struct {
	Type      entity.ScanType
	EPC       string
	Barcode   string
	RSSI      float64
	Latitude  *float64
	Longitude *float64
	Timestamp time.Time
}

type BatchSyncResult struct {
	Status     string
	Processed  int
	Duplicates int
	Errors     []BatchError
}

type BatchError struct {
	Index   int
	Message string
}

type BatchSyncUseCase struct {
	scanRepo   repository.ScanRepository
	assetRepo  repository.AssetRepository
	deviceRepo repository.DeviceRepository
	batchRepo  repository.BatchRepository
	publisher  event.EventPublisher
	logger     *zap.Logger
}

func NewBatchSyncUseCase(
	scanRepo repository.ScanRepository,
	assetRepo repository.AssetRepository,
	deviceRepo repository.DeviceRepository,
	batchRepo repository.BatchRepository,
	publisher event.EventPublisher,
	logger *zap.Logger,
) *BatchSyncUseCase {
	return &BatchSyncUseCase{
		scanRepo:   scanRepo,
		assetRepo:  assetRepo,
		deviceRepo: deviceRepo,
		batchRepo:  batchRepo,
		publisher:  publisher,
		logger:     logger,
	}
}

func (uc *BatchSyncUseCase) Execute(ctx context.Context, cmd BatchSyncCommand) (*BatchSyncResult, error) {
	// 1. Verficar Batch
	exists, err := uc.batchRepo.Exists(ctx, cmd.BatchID)
	if err != nil {
		return nil, err
	}
	if exists {
		return &BatchSyncResult{Status: "already_processed"}, nil
	}

	// 2. Verificar Device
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

	// 3. Procesar items localmente para envio masivo
	var toInsert []entity.ScanEvent
	var batchErrs []BatchError
	processed := 0

	for i, item := range cmd.Events {
		var assetID *uuid.UUID
		status := entity.ScanStatusUnknownTag

		if item.EPC != "" {
			asset, _ := uc.assetRepo.FindByEPC(ctx, item.EPC)
			if asset != nil {
				assetID = &asset.ID
				status = entity.ScanStatusProcessed
			}
		} else if item.Barcode != "" {
			asset, _ := uc.assetRepo.FindByBarcode(ctx, item.Barcode)
			if asset != nil {
				assetID = &asset.ID
				status = entity.ScanStatusProcessed
			}
		}

		scanEvent := entity.ScanEvent{
			ID:        uuid.New(),      // ID asig por cliente backend para compatibilidad batch si db id default demora
			DeviceID:  cmd.DeviceID,
			AssetID:   assetID,
			Type:      item.Type,
			EPC:       item.EPC,
			Barcode:   item.Barcode,
			RSSI:      item.RSSI,
			Latitude:  item.Latitude,
			Longitude: item.Longitude,
			Status:    status,
			BatchID:   &cmd.BatchID,
			CreatedAt: item.Timestamp,
		}
		toInsert = append(toInsert, scanEvent)
		processed++
		_ = i
	}

	// 4. CreateBatch en 1 insert
	if len(toInsert) > 0 {
		if err := uc.scanRepo.CreateBatch(ctx, toInsert); err != nil {
			uc.logger.Error("Failed to insert batch", zap.Error(err))
			return nil, err
		}
	}

	// 5. Registrar procesado
	pb := &repository.ProcessedBatch{
		BatchID:    cmd.BatchID,
		DeviceID:   cmd.DeviceID,
		Processed:  processed,
		Duplicates: 0, // Ignoramos colisiones avanzadas en este esqueleto
		ExpiresAt:  time.Now().Add(24 * time.Hour),
	}
	_ = uc.batchRepo.Create(ctx, pb)

	// 6. Act device seen (con timestamp de ahora)
	_ = uc.deviceRepo.UpdateLastSeen(ctx, cmd.DeviceID, time.Now())

	return &BatchSyncResult{
		Status:     "ok",
		Processed:  processed,
		Duplicates: 0,
		Errors:     batchErrs,
	}, nil
}
