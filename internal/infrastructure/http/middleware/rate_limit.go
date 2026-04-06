package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sytek.api.inventarios/pkg/errors"
)

func RateLimitMiddleware(db *gorm.DB, maxRequests int, windowSeconds int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("rl:%s", ip)
		
		userID, exists := c.Get("user_id")
		if exists {
			key = fmt.Sprintf("rl:%s:%s", ip, userID)
		}

		var allowed bool
		// Llama a la función pgSQL creada en migraciones
		err := db.Raw("SELECT check_rate_limit(?, ?, ?)", key, maxRequests, windowSeconds).Scan(&allowed).Error
		if err != nil {
			c.Next() // Fallback a permitir si falla postgres en esto momentaneamente
			return
		}

		if !allowed {
			_ = c.Error(errors.ErrRateLimited)
			c.Abort()
			return
		}

		c.Next()
	}
}
