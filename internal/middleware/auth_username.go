// internal/middleware/auth_username.go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	myerr "my-ecommerce/internal/errors"
	"my-ecommerce/internal/service"
)

// AuthUsernameMiddleware ตรวจ token และ username
func AuthUsernameMiddleware(authService service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": myerr.ErrMalformedAuthorization.Error()})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := authService.ValidateAccess(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.Set("username", claims.Username)

		// ตรวจสอบ username + token
		requestedUsername := c.GetHeader("X-Username") // สมมติเราส่ง header ชื่อ X-Username
		if requestedUsername != "" && requestedUsername != claims.Username {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token does not match username"})
			return
		}

		c.Next()
	}
}
