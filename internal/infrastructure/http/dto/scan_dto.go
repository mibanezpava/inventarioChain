package dto

type ScanEventRequest struct {
	Type      string   `json:"type" binding:"required,oneof=RFID BARCODE"`
	EPC       string   `json:"epc"`
	Barcode   string   `json:"barcode"`
	RSSI      float64  `json:"rssi"`
	Latitude  *float64 `json:"lat"`
	Longitude *float64 `json:"lng"`
	Timestamp string   `json:"timestamp" binding:"required"`
}

type BatchSyncRequest struct {
	DeviceID string             `json:"device_id" binding:"required,uuid"`
	BatchID  string             `json:"batch_id" binding:"required,uuid"`
	Events   []ScanEventRequest `json:"events" binding:"required,min=1,max=500"`
}

type ScanEventResponse struct {
	ID        string   `json:"id"`
	DeviceID  string   `json:"device_id"`
	AssetID   *string  `json:"asset_id,omitempty"`
	Type      string   `json:"type"`
	EPC       string   `json:"epc,omitempty"`
	Barcode   string   `json:"barcode,omitempty"`
	RSSI      float64  `json:"rssi"`
	Latitude  *float64 `json:"lat,omitempty"`
	Longitude *float64 `json:"lng,omitempty"`
	Status    string   `json:"status"`
	CreatedAt string   `json:"created_at"`
}

type BatchError struct {
	Index   int    `json:"index"`
	Message string `json:"message"`
}

type BatchSyncResponse struct {
	Status     string       `json:"status"`
	Processed  int          `json:"processed"`
	Duplicates int          `json:"duplicates"`
	Errors     []BatchError `json:"errors,omitempty"`
}
