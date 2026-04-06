package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sytek.api.inventarios/internal/config"
)

func main() {
	// 1. Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Logger con soporte para archivos rotativos
	w := zapcore.AddSync(&lumberjack.Logger{
		Filename:   cfg.LogFile,
		MaxSize:    100, // Megabytes
		MaxBackups: 5,
		MaxAge:     30, // Días
	})

	level, _ := zapcore.ParseLevel(cfg.LogLevel)

	var core zapcore.Core
	if cfg.Env == "development" {
		consoleConfig := zap.NewDevelopmentEncoderConfig()
		consoleConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

		core = zapcore.NewTee(
			// Imprimir a consola con color
			zapcore.NewCore(zapcore.NewConsoleEncoder(consoleConfig), zapcore.AddSync(os.Stdout), level),
			// Guardar a archivo en JSON
			zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), w, level),
		)
	} else {
		jsonConfig := zap.NewProductionEncoderConfig()
		core = zapcore.NewTee(
			zapcore.NewCore(zapcore.NewJSONEncoder(jsonConfig), zapcore.AddSync(os.Stdout), level),
			zapcore.NewCore(zapcore.NewJSONEncoder(jsonConfig), w, level),
		)
	}
	logger := zap.New(core)
	defer logger.Sync()

	// 3. Database
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 4. Inyección de dependencias con Wire
	router, pgListener, hub, cleanupJob, err := config.InitializeServer(db, logger, cfg)
	if err != nil {
		logger.Fatal("failed to initialize server via wire", zap.Error(err))
	}

	// 5. Iniciar background jobs y hub
	go hub.Run()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go pgListener.Start(ctx)
	go cleanupJob.Start(ctx)

	// 6. Servidor HTTP
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: router,
	}

	go func() {
		logger.Info("Starting server", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("listen error", zap.Error(err))
		}
	}()

	// 7. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutdown Server ...")

	cancel() // Cancela contextos asíncronos (Listener y Cleanup Job)

	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelTimeout()
	if err := srv.Shutdown(ctxTimeout); err != nil {
		logger.Fatal("Server Shutdown error", zap.Error(err))
	}
	logger.Info("Server exiting")
}
