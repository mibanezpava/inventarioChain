package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/domain/repository"
)

type BatchRepository struct {
	db *gorm.DB
}

func NewBatchRepository(db *gorm.DB) repository.BatchRepository {
	return &BatchRepository{db: db}
}

func (r *BatchRepository) Exists(ctx context.Context, batchID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&repository.ProcessedBatch{}).Where("batch_id = ?", batchID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *BatchRepository) Create(ctx context.Context, batch *repository.ProcessedBatch) error {
	return r.db.WithContext(ctx).Create(batch).Error
}
