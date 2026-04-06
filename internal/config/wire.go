//go:build wireinject
// +build wireinject

package config

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/internal/infrastructure/http/handler"
	"sytek.api.inventarios/internal/infrastructure/http/router"
	"sytek.api.inventarios/internal/infrastructure/notify"
	postg "sytek.api.inventarios/internal/infrastructure/persistence/postgres"
	"sytek.api.inventarios/internal/infrastructure/websocket"
	"sytek.api.inventarios/internal/usecase/asset"
	"sytek.api.inventarios/internal/usecase/auth"
	"sytek.api.inventarios/internal/usecase/device"
	"sytek.api.inventarios/internal/usecase/scan"
	"sytek.api.inventarios/pkg/cleanup"
	"sytek.api.inventarios/pkg/query"
)

// Fallback dummy event publisher until real is bound specifically or we rely purely on PG triggers
type stubPublisher struct{}

func (p *stubPublisher) Publish(ctx context.Context, channel string, payload any) error { return nil }

func providePublisher() repository.EventPublisher {
	return &stubPublisher{}
}

func ProvideQueryBuilder(db *gorm.DB) *query.QueryBuilder {
	allowedFields := map[string]string{
		"serial": "devices.serial",
		"model":  "devices.model",
		"type":      "scan_events.type",
		"device_id": "scan_events.device_id",
		"asset_id":  "scan_events.asset_id",
		"status":    "scan_events.status",
		"epc":       "scan_events.epc", // Se comparten
		"barcode":   "scan_events.barcode",
	}
	// Simplified one global builder for skeleton
	return query.NewQueryBuilder(db, allowedFields, []string{"created_at", "rssi"})
}

func ProvideRouter(
	scanH *handler.ScanHandler,
	assetH *handler.AssetHandler,
	deviceH *handler.DeviceHandler,
	authH *handler.AuthHandler,
	hub *websocket.Hub,
	sessionRepo repository.SessionRepository,
	db *gorm.DB,
	cfg *Config,
) *gin.Engine {
	return router.SetupRouter(scanH, assetH, deviceH, authH, hub, sessionRepo, db, cfg.JWTSecret, cfg.RateLimitRequests, cfg.RateLimitWindowSeconds)
}

func InitializeServer(db *gorm.DB, logger *zap.Logger, cfg *Config) (*gin.Engine, *notify.PGListener, *websocket.Hub, *cleanup.CleanupJob, error) {
	panic(wire.Build(
		// Common
		ProvideQueryBuilder,
		cleanup.NewCleanupJob,
		
		// Websocket
		websocket.NewHub,
		wire.Bind(new(repository.EventPublisher), new(*stubPublisher)),
		providePublisher, // Assuming stub for now, listener receives instead of publishes in go
		
		func(c *Config, h *websocket.Hub, l *zap.Logger) *notify.PGListener {
			return notify.NewPGListener(c.DatabaseURL, h, l)
		},

		// Repositories
		postg.NewScanRepository,
		postg.NewAssetRepository,
		postg.NewDeviceRepository,
		postg.NewUserRepository,
		postg.NewSessionRepository,
		postg.NewBatchRepository,

		// Usecases Scan
		scan.NewRegisterScanUseCase,
		scan.NewBatchSyncUseCase,
		scan.NewListScansUseCase,
		scan.NewGetScanStatsUseCase,

		// Usecases Asset
		asset.NewCreateAssetUseCase,
		asset.NewUpdateAssetUseCase,
		asset.NewDeleteAssetUseCase,
		asset.NewGetAssetUseCase,
		asset.NewListAssetsUseCase,
		asset.NewGetAssetHistoryUseCase,

		// Usecases Device
		device.NewRegisterDeviceUseCase,
		device.NewListDevicesUseCase,

		// Usecases Auth
		func(u repository.UserRepository, s repository.SessionRepository, c *Config, l *zap.Logger) *auth.LoginUseCase {
			return auth.NewLoginUseCase(u, s, c.JWTSecret, l)
		},
		auth.NewLogoutUseCase,
		func(u repository.UserRepository, s repository.SessionRepository, c *Config, l *zap.Logger) *auth.RefreshTokenUseCase {
			return auth.NewRefreshTokenUseCase(u, s, c.JWTSecret, l)
		},

		// Handlers
		handler.NewScanHandler,
		handler.NewAssetHandler,
		handler.NewDeviceHandler,
		handler.NewAuthHandler,

		// Router
		ProvideRouter,
	))
}
