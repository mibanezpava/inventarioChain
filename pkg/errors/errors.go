package errors

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DomainError represents a business logic or application error
type DomainError struct {
	Code    string `json:"code"`
	Status  int    `json:"-"`
	Message string `json:"message"`
}

func (e *DomainError) Error() string { return e.Message }

// NewDomainError creates a new DomainError
func NewDomainError(code string, status int, message string) *DomainError {
	return &DomainError{
		Code:    code,
		Status:  status,
		Message: message,
	}
}

// IsDomainError checks if an error is a DomainError
func IsDomainError(err error) bool {
	var de *DomainError
	return errors.As(err, &de)
}

// Predefined domain errors
var (
	ErrDeviceNotFound    = NewDomainError("DEVICE_NOT_FOUND", http.StatusNotFound, "device not found")
	ErrDeviceInactive    = NewDomainError("DEVICE_INACTIVE", http.StatusForbidden, "device is inactive")
	ErrAssetNotFound     = NewDomainError("ASSET_NOT_FOUND", http.StatusNotFound, "asset not found")
	ErrAssetEPCTaken     = NewDomainError("ASSET_EPC_TAKEN", http.StatusConflict, "EPC already assigned to another asset")
	ErrAssetBarcodeTaken = NewDomainError("ASSET_BARCODE_TAKEN", http.StatusConflict, "barcode already assigned to another asset")
	ErrBatchProcessed    = NewDomainError("BATCH_PROCESSED", http.StatusOK, "batch already processed")
	ErrUnauthorized      = NewDomainError("UNAUTHORIZED", http.StatusUnauthorized, "invalid or expired token")
	ErrForbidden         = NewDomainError("FORBIDDEN", http.StatusForbidden, "insufficient permissions")
	ErrRateLimited       = NewDomainError("RATE_LIMITED", http.StatusTooManyRequests, "too many requests")
	ErrInvalidInput      = NewDomainError("INVALID_INPUT", http.StatusBadRequest, "invalid request data")
	ErrUserNotFound      = NewDomainError("USER_NOT_FOUND", http.StatusNotFound, "user not found")
	ErrInvalidPassword   = NewDomainError("INVALID_PASSWORD", http.StatusUnauthorized, "invalid credentials")
)

// ErrorHandler is a Gin middleware that handles errors centrally
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			var de *DomainError

			if errors.As(err, &de) {
				c.JSON(de.Status, de)
				return
			}

			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, DomainError{
					Code:    "NOT_FOUND",
					Message: "resource not found",
				})
				return
			}

			// Manejo por defecto (error interno 500)
			c.JSON(http.StatusInternalServerError, DomainError{
				Code:    "INTERNAL_ERROR",
				Message: "an unexpected error occurred",
			})
		}
	}
}
