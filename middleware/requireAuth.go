package middleware

import (
	"fmt"
	"go-auth/initializers"
	"go-auth/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

func RequireAuth(c *gin.Context) {
	// Get the token from Authorization header (Bearer token)
	tokenString := c.GetHeader("Authorization")

	// Check if Authorization header exists
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Authorization token required",
		})
		c.Abort()
		return
	}

	// Remove "Bearer " prefix if present
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	// Parse and validate the JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method is HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// Return the secret key for validation
		return []byte(os.Getenv("SECRET")), nil
	})

	// Check if token parsing failed
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid or expired token",
		})
		c.Abort()
		return
	}

	// Extract claims from token
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Check if token has expired
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Token has expired",
			})
			c.Abort()
			return
		}

		// Parse UUID from token's "sub" claim
		userIDStr, ok := claims["sub"].(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid token format",
			})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid user ID in token",
			})
			c.Abort()
			return
		}

		// Find the user from token's "sub" claim (user ID)
		var user models.User
		initializers.DB.First(&user, "id = ?", userID)

		// Check if user exists in database
		if user.ID == uuid.Nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not found",
			})
			c.Abort()
			return
		}

		// Attach user to context for use in handlers
		c.Set("user", user)

		// Continue to next handler
		c.Next()
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid token claims",
		})
		c.Abort()
		return
	}
}
