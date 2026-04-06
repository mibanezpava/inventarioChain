package cleanup

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CleanupJob struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewCleanupJob(db *gorm.DB, logger *zap.Logger) *CleanupJob {
	return &CleanupJob{
		db:     db,
		logger: logger,
	}
}

func (j *CleanupJob) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			j.run()
		case <-ctx.Done():
			j.logger.Info("Cleanup job stopped")
			return
		}
	}
}

func (j *CleanupJob) run() {
	queries := []string{
		"DELETE FROM sessions WHERE expires_at < NOW()",
		"DELETE FROM processed_batches WHERE expires_at < NOW()",
		"DELETE FROM rate_limits WHERE window_start < NOW() - INTERVAL '1 hour'",
	}
	for _, q := range queries {
		result := j.db.Exec(q)
		if result.Error != nil {
			j.logger.Error("failed cleanup query", zap.String("query", q), zap.Error(result.Error))
		} else {
			j.logger.Info("cleanup", zap.String("query", q), zap.Int64("rows_deleted", result.RowsAffected))
		}
	}
}
