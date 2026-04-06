package entity

import (
	"time"

	"github.com/google/uuid"
)

type AssetStatus string

const (
	AssetStatusActive   AssetStatus = "active"
	AssetStatusInactive AssetStatus = "inactive"
	AssetStatusLost     AssetStatus = "lost"
)

type Asset struct {
	ID          uuid.UUID
	Code        string
	Name        string
	Description string
	CategoryID  *uuid.UUID
	LocationID  *uuid.UUID
	EPC         string
	Barcode     string
	Metadata    map[string]interface{}
	Status      AssetStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}
