package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"sytek.api.inventarios/internal/infrastructure/http/dto"
	"sytek.api.inventarios/internal/usecase/asset"
	"sytek.api.inventarios/pkg/errors"
	"sytek.api.inventarios/pkg/query"
)

type AssetHandler struct {
	createAsset     *asset.CreateAssetUseCase
	updateAsset     *asset.UpdateAssetUseCase
	deleteAsset     *asset.DeleteAssetUseCase
	getAsset        *asset.GetAssetUseCase
	listAssets      *asset.ListAssetsUseCase
	getAssetHistory *asset.GetAssetHistoryUseCase
	allowedFields   map[string]string
}

func NewAssetHandler(
	createAsset *asset.CreateAssetUseCase,
	updateAsset *asset.UpdateAssetUseCase,
	deleteAsset *asset.DeleteAssetUseCase,
	getAsset *asset.GetAssetUseCase,
	listAssets *asset.ListAssetsUseCase,
	getAssetHistory *asset.GetAssetHistoryUseCase,
) *AssetHandler {
	return &AssetHandler{
		createAsset:     createAsset,
		updateAsset:     updateAsset,
		deleteAsset:     deleteAsset,
		getAsset:        getAsset,
		listAssets:      listAssets,
		getAssetHistory: getAssetHistory,
		allowedFields: map[string]string{
			"code":        "assets.code",
			"name":        "assets.name",
			"status":      "assets.status",
			"category_id": "assets.category_id",
			"location_id": "assets.location_id",
			"epc":         "assets.epc",
			"barcode":     "assets.barcode",
			"q":           "assets.name", // handled inside query builder usually
		},
	}
}

func (h *AssetHandler) Create(c *gin.Context) {
	var req dto.CreateAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	var catID, locID *uuid.UUID
	if req.CategoryID != nil {
		u, _ := uuid.Parse(*req.CategoryID)
		catID = &u
	}
	if req.LocationID != nil {
		u, _ := uuid.Parse(*req.LocationID)
		locID = &u
	}

	res, err := h.createAsset.Execute(c.Request.Context(), asset.CreateAssetCommand{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		CategoryID:  catID,
		LocationID:  locID,
		EPC:         req.EPC,
		Barcode:     req.Barcode,
		Metadata:    req.Metadata,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *AssetHandler) List(c *gin.Context) {
	params, _ := query.ParseFromGin(c, h.allowedFields)

	res, err := h.listAssets.Execute(c.Request.Context(), asset.ListAssetsQuery{
		Params: params,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AssetHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	res, err := h.getAsset.Execute(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AssetHandler) Update(c *gin.Context) {
	// Not strictly detailed but usually mirrors Create
	c.JSON(http.StatusNotImplemented, gin.H{"msg": "TODO: update asset request parsing"})
}

func (h *AssetHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	if err := h.deleteAsset.Execute(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *AssetHandler) History(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		_ = c.Error(errors.ErrInvalidInput)
		return
	}

	params, _ := query.ParseFromGin(c, h.allowedFields)

	res, err := h.getAssetHistory.Execute(c.Request.Context(), asset.GetAssetHistoryQuery{
		AssetID: id,
		Params:  params,
	})

	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, res)
}
