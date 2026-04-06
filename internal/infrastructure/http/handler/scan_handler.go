package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/infrastructure/http/dto"
	"sytek.api.inventarios/internal/usecase/scan"
	"sytek.api.inventarios/pkg/errors"
	"sytek.api.inventarios/pkg/query"
)

type ScanHandler struct {
	registerScan  *scan.RegisterScanUseCase
	batchSync     *scan.BatchSyncUseCase
	listScans     *scan.ListScansUseCase
	getScanStats  *scan.GetScanStatsUseCase
	allowedFields map[string]string
}

func NewScanHandler(
	registerScan *scan.RegisterScanUseCase,
	batchSync *scan.BatchSyncUseCase,
	listScans *scan.ListScansUseCase,
	getScanStats *scan.GetScanStatsUseCase,
) *ScanHandler {
	return &ScanHandler{
		registerScan: registerScan,
		batchSync:    batchSync,
		listScans:    listScans,
		getScanStats: getScanStats,
		allowedFields: map[string]string{
			"type":      "scan_events.type",
			"device_id": "scan_events.device_id",
			"asset_id":  "scan_events.asset_id",
			"status":    "scan_events.status",
			"epc":       "scan_events.epc",
			"barcode":   "scan_events.barcode",
			"from":      "scan_events.created_at",
			"to":        "scan_events.created_at",
		},
	}
}

func (h *ScanHandler) Register(c *gin.Context) {
	deviceStr := c.GetHeader("X-Device-ID") // Ej: viene en header o de la auth
	if deviceStr == "" {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}
	deviceID, err := uuid.Parse(deviceStr)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	var req dto.ScanEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	timestamp, err := time.Parse(time.RFC3339, req.Timestamp)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	res, err := h.registerScan.Execute(c.Request.Context(), scan.RegisterScanCommand{
		DeviceID:  deviceID,
		Type:      entity.ScanType(req.Type),
		EPC:       req.EPC,
		Barcode:   req.Barcode,
		RSSI:      req.RSSI,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		Timestamp: timestamp,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *ScanHandler) BatchSync(c *gin.Context) {
	var req dto.BatchSyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	deviceID, _ := uuid.Parse(req.DeviceID)
	batchID, _ := uuid.Parse(req.BatchID)

	var events []scan.BatchScanItem
	for _, item := range req.Events {
		timestamp, _ := time.Parse(time.RFC3339, item.Timestamp)
		events = append(events, scan.BatchScanItem{
			Type:      entity.ScanType(item.Type),
			EPC:       item.EPC,
			Barcode:   item.Barcode,
			RSSI:      item.RSSI,
			Latitude:  item.Latitude,
			Longitude: item.Longitude,
			Timestamp: timestamp,
		})
	}

	res, err := h.batchSync.Execute(c.Request.Context(), scan.BatchSyncCommand{
		DeviceID: deviceID,
		BatchID:  batchID,
		Events:   events,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	// Status 207 Multi-Status o 200 dependiend de conflictos en tu lógica de API, 200 aqui par simplificar
	c.JSON(http.StatusOK, res)
}

func (h *ScanHandler) List(c *gin.Context) {
	params, err := query.ParseFromGin(c, h.allowedFields)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	res, err := h.listScans.Execute(c.Request.Context(), scan.ListScansQuery{
		Params: params,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *ScanHandler) GetByID(c *gin.Context) {
	// Not specifically detailed in prompt usecases but implied
	c.JSON(http.StatusNotImplemented, gin.H{"msg": "TODO get scan by ID"})
}

func (h *ScanHandler) Stats(c *gin.Context) {
	params, _ := query.ParseFromGin(c, h.allowedFields)

	res, err := h.getScanStats.Execute(c.Request.Context(), scan.GetScanStatsQuery{
		Params: params,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}
