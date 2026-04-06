package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/repository"
)

type LogoutCommand struct {
	RefreshToken string
}

type LogoutUseCase struct {
	sessionRepo repository.SessionRepository
	logger      *zap.Logger
}

func NewLogoutUseCase(sessionRepo repository.SessionRepository, logger *zap.Logger) *LogoutUseCase {
	return &LogoutUseCase{
		sessionRepo: sessionRepo,
		logger:      logger,
	}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, cmd LogoutCommand) error {
	hash := sha256.Sum256([]byte(cmd.RefreshToken))
	hashStr := hex.EncodeToString(hash[:])

	err := uc.sessionRepo.DeleteByTokenHash(ctx, hashStr)
	if err != nil {
		uc.logger.Error("failed to delete session during logout", zap.Error(err))
		return err
	}
	return nil
}
