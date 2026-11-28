package middleware

import (
	"fmt"
	"net/http"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret []byte) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString, err := ctx.Cookie("session_token")
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
			ctx.Abort()
			return
		}
		claims := &dto.MyClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			ctx.JSON(401, gin.H{"error": "invalid or expired token"})
			ctx.Abort()
			return
		}

		// Put user info into context for downstream handlers
		ctx.Set("userId", claims.Id)
		ctx.Set("username", claims.Username)
		ctx.Set("role", claims.Role)

		// fmt.Println("Token String: " + tokenString)
		ctx.Next()
	}
}
