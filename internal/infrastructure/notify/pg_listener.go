package notify

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"sytek.api.inventarios/internal/infrastructure/websocket"
)

type PGListener struct {
	connStr string
	hub     *websocket.Hub
	logger  *zap.Logger
}

func NewPGListener(connStr string, hub *websocket.Hub, logger *zap.Logger) *PGListener {
	return &PGListener{
		connStr: connStr,
		hub:     hub,
		logger:  logger,
	}
}

func (l *PGListener) Start(ctx context.Context) error {
	backoff := 1 * time.Second
	maxBackoff := 30 * time.Second

	for {
		select {
		case <-ctx.Done():
			l.logger.Info("Stopping PG Listener due to context cancellation")
			return nil
		default:
			l.logger.Info("Connecting to postgres for LISTEN scan_events")
			err := l.listenAndBroadcast(ctx)
			if err != nil {
				l.logger.Error("Error on PG LISTEN, reconnecting...", zap.Error(err), zap.Duration("backoff", backoff))
				time.Sleep(backoff)
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			} else {
				// Reseteo exitoso normal
				backoff = 1 * time.Second
			}
		}
	}
}

func (l *PGListener) listenAndBroadcast(ctx context.Context) error {
	poolCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(poolCtx, l.connStr)
	if err != nil {
		return err
	}
	defer pool.Close()

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, "LISTEN scan_events;")
	if err != nil {
		return err
	}

	l.logger.Info("Listening for scan_events on postgres database")

	for {
		notification, err := conn.Conn().WaitForNotification(ctx)
		if err != nil {
			return err
		}
		
		l.logger.Debug("Received notification", zap.String("channel", notification.Channel), zap.String("payload", notification.Payload))
		
		// Broadcast to all active websockets
		l.hub.Broadcast([]byte(notification.Payload))
	}
}
