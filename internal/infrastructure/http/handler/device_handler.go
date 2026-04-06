package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/infrastructure/http/dto"
	"sytek.api.inventarios/internal/usecase/device"
	"sytek.api.inventarios/pkg/errors"
	"sytek.api.inventarios/pkg/query"
)

type DeviceHandler struct {
	registerDevice *device.RegisterDeviceUseCase
	listDevices    *device.ListDevicesUseCase
	allowedFields  map[string]string
}

func NewDeviceHandler(
	registerDevice *device.RegisterDeviceUseCase,
	listDevices *device.ListDevicesUseCase,
) *DeviceHandler {
	return &DeviceHandler{
		registerDevice: registerDevice,
		listDevices:    listDevices,
		// Example allowed fields
		allowedFields: map[string]string{
			"serial": "devices.serial",
			"model":  "devices.model",
		},
	}
}

func (h *DeviceHandler) Register(c *gin.Context) {
	var req dto.RegisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	res, err := h.registerDevice.Execute(c.Request.Context(), device.RegisterDeviceCommand{
		Serial:     req.Serial,
		Model:      entity.DeviceModel(req.Model),
		Name:       req.Name,
		LocationID: req.LocationID,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *DeviceHandler) List(c *gin.Context) {
	params, err := query.ParseFromGin(c, h.allowedFields)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	res, err := h.listDevices.Execute(c.Request.Context(), device.ListDevicesQuery{
		Params: params,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}
