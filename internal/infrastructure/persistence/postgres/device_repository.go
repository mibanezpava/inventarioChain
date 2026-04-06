package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/query"
)

type DeviceRepository struct {
	db      *gorm.DB
	builder *query.QueryBuilder
}

func NewDeviceRepository(db *gorm.DB, builder *query.QueryBuilder) repository.DeviceRepository {
	return &DeviceRepository{
		db:      db,
		builder: builder,
	}
}

func (r *DeviceRepository) Create(ctx context.Context, device *entity.Device) error {
	return r.db.WithContext(ctx).Create(device).Error
}

func (r *DeviceRepository) Update(ctx context.Context, device *entity.Device) error {
	return r.db.WithContext(ctx).Save(device).Error
}

func (r *DeviceRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Device, error) {
	var device entity.Device
	if err := r.db.WithContext(ctx).First(&device, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

func (r *DeviceRepository) FindBySerial(ctx context.Context, serial string) (*entity.Device, error) {
	var device entity.Device
	if err := r.db.WithContext(ctx).First(&device, "serial = ?", serial).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &device, nil
}

func (r *DeviceRepository) FindAll(ctx context.Context, params query.QueryParams) ([]entity.Device, int64, error) {
	var devices []entity.Device
	var total int64

	q := r.builder.Apply(params).WithContext(ctx).Model(&entity.Device{})
	
	countParams := params
	countParams.Page = 0
	countParams.Limit = 0
	countQ := r.builder.Apply(countParams).WithContext(ctx).Model(&entity.Device{})

	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Find(&devices).Error; err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

func (r *DeviceRepository) UpdateLastSeen(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.db.WithContext(ctx).Model(&entity.Device{}).Where("id = ?", id).Update("last_seen_at", at).Error
}
