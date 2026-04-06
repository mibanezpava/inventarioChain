package entity

import (
	"time"

	"github.com/google/uuid"
)

type DeviceModel string

const (
	DeviceModelC72 DeviceModel = "C72"
	DeviceModelP80 DeviceModel = "P80"
	DeviceModelR3  DeviceModel = "R3"
)

type Device struct {
	ID         uuid.UUID
	Serial     string
	Model      DeviceModel
	Name       string
	LocationID *uuid.UUID
	LastSeenAt *time.Time
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
