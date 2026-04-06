package dto

// Minimal generic payload implementation
// For a complete map see domain/entity structure
type CreateAssetRequest struct {
	Code        string                 `json:"code" binding:"required"`
	Name        string                 `json:"name" binding:"required"`
	Description string                 `json:"description"`
	CategoryID  *string                `json:"category_id" binding:"omitempty,uuid"`
	LocationID  *string                `json:"location_id" binding:"omitempty,uuid"`
	EPC         string                 `json:"epc"`
	Barcode     string                 `json:"barcode"`
	Metadata    map[string]interface{} `json:"metadata"`
}
