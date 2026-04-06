package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"sytek.api.inventarios/internal/domain/entity"
	"sytek.api.inventarios/internal/domain/repository"
	"sytek.api.inventarios/pkg/errors"
)

type LoginCommand struct {
	Email    string
	Password string
	DeviceID *uuid.UUID
}

type AuthUserDTO struct {
	ID    uuid.UUID       `json:"id"`
	Email string          `json:"email"`
	Name  string          `json:"name"`
	Role  entity.UserRole `json:"role"`
}

type LoginResult struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	User         AuthUserDTO `json:"user"`
}

type LoginUseCase struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	jwtSecret   string
	logger      *zap.Logger
}

func NewLoginUseCase(userRepo repository.UserRepository, sessionRepo repository.SessionRepository, jwtSecret string, logger *zap.Logger) *LoginUseCase {
	return &LoginUseCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		jwtSecret:   jwtSecret,
		logger:      logger,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, cmd LoginCommand) (*LoginResult, error) {
	// 1. Buscar a usuario por correo
	user, err := uc.userRepo.FindByEmail(ctx, cmd.Email)
	if err != nil {
		uc.logger.Warn("Failed login attempt, invalid email", zap.String("email", cmd.Email))
		return nil, errors.ErrInvalidPassword
	}

	// 2. Verificar pwd
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(cmd.Password)); err != nil {
		uc.logger.Warn("Failed login attempt, invalid password", zap.String("email", cmd.Email))
		return nil, errors.ErrInvalidPassword
	}

	// 3. Status activo
	if !user.IsActive {
		uc.logger.Warn("Failed login attempt, inactive user", zap.String("email", cmd.Email))
		return nil, errors.NewDomainError("USER_INACTIVE", 403, "user is inactive")
	}

	// 4. Generar tokens (Access: 1h, Refresh: 7d)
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
	accessStr, err := accessToken.SignedString([]byte(uc.jwtSecret))
	if err != nil {
		return nil, err
	}

	refreshExp := now.Add(7 * 24 * time.Hour)
	refreshClaims := jwt.MapClaims{
		"sub":  user.ID.String(),
		"exp":  refreshExp.Unix(),
		"iat":  now.Unix(),
		"type": "refresh",
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshStr, err := refreshToken.SignedString([]byte(uc.jwtSecret))
	if err != nil {
		return nil, err
	}

	// 5. Guardar hash de Refresh Token en sesión
	hash := sha256.Sum256([]byte(refreshStr))
	hashStr := hex.EncodeToString(hash[:])

	session := &repository.Session{
		UserID:    user.ID,
		DeviceID:  cmd.DeviceID,
		TokenHash: hashStr,
		ExpiresAt: refreshExp,
	}

	if err := uc.sessionRepo.Create(ctx, session); err != nil {
		uc.logger.Error("Failed to save session", zap.Error(err))
		return nil, err
	}

	return &LoginResult{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresIn:    3600, // 1 hour
		User: AuthUserDTO{
			ID:    user.ID,
			Email: user.Email,
			Name:  user.Name,
			Role:  user.Role,
		},
	}, nil
}
