package entity

import (
	"time"

	"github.com/google/uuid"
)

type ScanType string
type ScanStatus string

const (
	ScanTypeRFID    ScanType = "RFID"
	ScanTypeBarcode ScanType = "BARCODE"
)

const (
	ScanStatusPending    ScanStatus = "pending"
	ScanStatusProcessed  ScanStatus = "processed"
	ScanStatusDuplicate  ScanStatus = "duplicate"
	ScanStatusUnknownTag ScanStatus = "unknown_tag"
)

type ScanEvent struct {
	ID        uuid.UUID
	DeviceID  uuid.UUID
	AssetID   *uuid.UUID
	Type      ScanType
	EPC       string
	Barcode   string
	RSSI      float64
	Latitude  *float64
	Longitude *float64
	Status    ScanStatus
	BatchID   *uuid.UUID
	CreatedAt time.Time
	Device    *Device
	Asset     *Asset
}
