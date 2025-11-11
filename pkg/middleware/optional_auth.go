package middleware

import (
	"strings"

	"server/pkg/jwt"

	"github.com/gin-gonic/gin"
	jwtv "github.com/golang-jwt/jwt/v5"
)

// OptionalAuth parses Authorization header if present and sets userId in context.
// It never aborts the request on missing/invalid token.
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			if token, err := jwt.ParseToken(tokenStr); err == nil && token.Valid {
				if claims, ok := token.Claims.(jwtv.MapClaims); ok {
					if sub, ok2 := claims["sub"].(float64); ok2 {
						c.Set("userId", uint(sub))
					}
				}
			}
		}
		c.Next()
	}
}
