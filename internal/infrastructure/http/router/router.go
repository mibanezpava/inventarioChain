package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/internal/infrastructure/http/handler"
	"sytek.api.inventarios/internal/infrastructure/http/middleware"
	"sytek.api.inventarios/internal/infrastructure/websocket"
	myerrors "sytek.api.inventarios/pkg/errors"
)

func SetupRouter(
	scanHandler *handler.ScanHandler,
	assetHandler *handler.AssetHandler,
	deviceHandler *handler.DeviceHandler,
	authHandler *handler.AuthHandler,
	hub *websocket.Hub,
	sessionRepo repository.SessionRepository,
	db *gorm.DB,
	jwtSecret string,
	maxReq int,
	winSecs int,
) *gin.Engine {
	r := gin.New()
	
	// Middlewares
	r.Use(gin.Recovery())
	r.Use(myerrors.ErrorHandler())
	
	api := r.Group("/api/v1")
	
	// Auth
	authG := api.Group("/auth")
	{
		authG.POST("/login", authHandler.Login)
		authG.POST("/refresh", authHandler.Refresh)
		authG.POST("/logout", authHandler.Logout)
		authG.POST("/device/register", deviceHandler.Register)
	}

	// Protected Group
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(sessionRepo, jwtSecret))
	protected.Use(middleware.RateLimitMiddleware(db, maxReq, winSecs))

	scansG := protected.Group("/scans")
	{
		scansG.POST("", scanHandler.Register)
		scansG.POST("/batch", scanHandler.BatchSync)
		scansG.GET("", scanHandler.List)
		scansG.GET("/stats", scanHandler.Stats)
		scansG.GET("/:id", scanHandler.GetByID)
	}

	assetsG := protected.Group("/assets")
	{
		assetsG.POST("", assetHandler.Create)
		assetsG.GET("", assetHandler.List)
		assetsG.GET("/:id", assetHandler.GetByID)
		assetsG.PUT("/:id", assetHandler.Update)
		assetsG.DELETE("/:id", assetHandler.Delete)
		assetsG.GET("/:id/history", assetHandler.History)
	}

	devicesG := protected.Group("/devices")
	{
		devicesG.GET("", deviceHandler.List)
	}

	// WebSocket Route
	r.GET("/ws", func(c *gin.Context) {
		hub.ServeWS(c, jwtSecret)
	})

	return r
}
