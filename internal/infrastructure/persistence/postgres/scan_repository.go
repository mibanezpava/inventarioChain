package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/query"
)

type ScanRepository struct {
	db      *gorm.DB
	builder *query.QueryBuilder
}

func NewScanRepository(db *gorm.DB, builder *query.QueryBuilder) repository.ScanRepository {
	return &ScanRepository{
		db:      db,
		builder: builder,
	}
}

func (r *ScanRepository) Create(ctx context.Context, scan *entity.ScanEvent) error {
	return r.db.WithContext(ctx).Create(scan).Error
}

func (r *ScanRepository) CreateBatch(ctx context.Context, scans []entity.ScanEvent) error {
	return r.db.WithContext(ctx).CreateInBatches(scans, 100).Error
}

func (r *ScanRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.ScanEvent, error) {
	var scan entity.ScanEvent
	if err := r.db.WithContext(ctx).Preload("Device").Preload("Asset").First(&scan, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Let the usecase/handler wrap it in domain error
		}
		return nil, err
	}
	return &scan, nil
}

func (r *ScanRepository) FindAll(ctx context.Context, params query.QueryParams) ([]entity.ScanEvent, int64, error) {
	var scans []entity.ScanEvent
	var total int64

	q := r.builder.Apply(params).WithContext(ctx).Model(&entity.ScanEvent{})
	
	// Clean query for count without limit/offset
	countParams := params
	countParams.Page = 0
	countParams.Limit = 0
	countQ := r.builder.Apply(countParams).WithContext(ctx).Model(&entity.ScanEvent{})
	
	if err := countQ.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Find(&scans).Error; err != nil {
		return nil, 0, err
	}

	return scans, total, nil
}

func (r *ScanRepository) FindByAsset(ctx context.Context, assetID uuid.UUID, params query.QueryParams) ([]entity.ScanEvent, int64, error) {
	// Add preset filter
	params.Filters = append(params.Filters, query.Filter{Field: "asset_id", Operator: query.OpEq, Value: assetID.String()})
	return r.FindAll(ctx, params)
}

func (r *ScanRepository) FindByDevice(ctx context.Context, deviceID uuid.UUID, params query.QueryParams) ([]entity.ScanEvent, int64, error) {
	// Add preset filter
	params.Filters = append(params.Filters, query.Filter{Field: "device_id", Operator: query.OpEq, Value: deviceID.String()})
	return r.FindAll(ctx, params)
}

func (r *ScanRepository) GetStats(ctx context.Context, params query.QueryParams) (*repository.ScanStats, error) {
	// Implementation simplified for eskeleton
	stats := &repository.ScanStats{
		ByType:   make(map[string]int64),
		ByDevice: make(map[string]int64),
	}
	
	// Total
	r.db.WithContext(ctx).Model(&entity.ScanEvent{}).Count(&stats.TotalScans)

	// ByType
	type ResultCount struct {
		Key   string
		Count int64
	}
	var typeResults []ResultCount
	r.db.WithContext(ctx).Model(&entity.ScanEvent{}).Select("type as key, count(*) as count").Group("type").Scan(&typeResults)
	for _, res := range typeResults {
		stats.ByType[res.Key] = res.Count
	}

	// Unknown Tags
	r.db.WithContext(ctx).Model(&entity.ScanEvent{}).Where("status = ?", entity.ScanStatusUnknownTag).Count(&stats.UnknownTags)
	
	return stats, nil
}
