package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"

	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type RefreshTokenCommand struct {
	Token string
}

type RefreshTokenUseCase struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtSecret   string
	logger      *zap.Logger
}

func NewRefreshTokenUseCase(userRepo repository.UserRepository, sessionRepo repository.SessionRepository, jwtSecret string, logger *zap.Logger) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtSecret:   jwtSecret,
		logger:      logger,
	}
}

func (uc *RefreshTokenUseCase) Execute(ctx context.Context, cmd RefreshTokenCommand) (*LoginResult, error) {
	tokenStr := strings.TrimPrefix(cmd.Token, "Bearer ")

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(uc.jwtSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.ErrUnauthorized
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["type"] != "refresh" {
		return nil, errors.ErrUnauthorized
	}

	hash := sha256.Sum256([]byte(tokenStr))
	hashStr := hex.EncodeToString(hash[:])

	// Verificar en DB
	session, err := uc.sessionRepo.FindByTokenHash(ctx, hashStr)
	if err != nil || session.ExpiresAt.Before(time.Now()) {
		return nil, errors.ErrUnauthorized
	}

	// Borrar sesion anterior
	_ = uc.sessionRepo.DeleteByTokenHash(ctx, hashStr)

	// Fetch de usuario para checar si aun esta activo
	user, err := uc.userRepo.FindByID(ctx, session.UserID)
	if err != nil || !user.IsActive {
		return nil, errors.ErrUnauthorized
	}

	// Generar nueva sesion (llamamos la misma logica de LoginUseCase idealmente, aqui la reescribiremos directo)
	now := time.Now()
	accessExp := now.Add(1 * time.Hour)
	accessClaims := jwt.MapClaims{
		"sub":  user.ID.String(),
		"role": string(user.Role),
		"exp":  accessExp.Unix(),
		"iat":  now.Unix(),
		"type": "access",
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessStr, _ := accessToken.SignedString([]byte(uc.jwtSecret))

	refreshExp := now.Add(7 * 24 * time.Hour)
	refreshClaims := jwt.MapClaims{
		"sub":  user.ID.String(),
		"exp":  refreshExp.Unix(),
		"iat":  now.Unix(),
		"type": "refresh",
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshStr, _ := refreshToken.SignedString([]byte(uc.jwtSecret))

	newHash := sha256.Sum256([]byte(refreshStr))
	newHashStr := hex.EncodeToString(newHash[:])

	newSession := &repository.Session{
		UserID:    user.ID,
		DeviceID:  session.DeviceID,
		TokenHash: newHashStr,
		ExpiresAt: refreshExp,
	}

	if err := uc.sessionRepo.Create(ctx, newSession); err != nil {
		uc.logger.Error("Failed to save session", zap.Error(err))
		return nil, err
	}

	return &LoginResult{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresIn:    3600,
		User: AuthUserDTO{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  user.Role,
		},
	}, nil
}
