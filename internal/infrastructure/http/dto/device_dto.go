package dto

type RegisterDeviceRequest struct {
	Serial     string  `json:"serial" binding:"required"`
	Model      string  `json:"model" binding:"required,oneof=C72 P80 R3"`
	Name       string  `json:"name"`
	LocationID *string `json:"location_id" binding:"omitempty,uuid"`
}
