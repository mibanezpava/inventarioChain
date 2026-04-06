package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/query"
)

type AssetRepository struct {
	db      *gorm.DB
	builder *query.QueryBuilder
}

func NewAssetRepository(db *gorm.DB, builder *query.QueryBuilder) repository.AssetRepository {
	return &AssetRepository{
		db:      db,
		builder: builder,
	}
}

func (r *AssetRepository) Create(ctx context.Context, asset *entity.Asset) error {
	return r.db.WithContext(ctx).Create(asset).Error
}

func (r *AssetRepository) Update(ctx context.Context, asset *entity.Asset) error {
	return r.db.WithContext(ctx).Save(asset).Error
}

func (r *AssetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.Asset{}, "id = ?", id).Error
}

func (r *AssetRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Asset, error) {
	var asset entity.Asset
	if err := r.db.WithContext(ctx).First(&asset, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Retorna nil explicitamente si no existe
		}
		return nil, err
	}
	return &asset, nil
}

func (r *AssetRepository) FindByEPC(ctx context.Context, epc string) (*entity.Asset, error) {
	var asset entity.Asset
	if err := r.db.WithContext(ctx).First(&asset, "epc = ?", epc).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &asset, nil
}

func (r *AssetRepository) FindByBarcode(ctx context.Context, barcode string) (*entity.Asset, error) {
	var asset entity.Asset
	if err := r.db.WithContext(ctx).First(&asset, "barcode = ?", barcode).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &asset, nil
}

func (r *AssetRepository) FindAll(ctx context.Context, params query.QueryParams) ([]entity.Asset, int64, error) {
	var assets []entity.Asset
	var total int64

	q := r.builder.Apply(params).WithContext(ctx).Model(&entity.Asset{})
	
	countParams := params
	countParams.Page = 0
	countParams.Limit = 0
	countQ := r.builder.Apply(countParams).WithContext(ctx).Model(&entity.Asset{})

	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Find(&assets).Error; err != nil {
		return nil, 0, err
	}

	return assets, total, nil
}
