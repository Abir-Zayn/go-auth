package middleware

import (
	"go-auth/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequireOwnership ensures the authenticated user can only access their own profile
func RequireOwnership(c *gin.Context) {
	// Get the authenticated user from context (set by RequireAuth middleware)
	userInterface, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		c.Abort()
		return
	}

	// Type assert to User model
	user, ok := userInterface.(models.User)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get user information",
		})
		c.Abort()
		return
	}

	// Get the :id parameter from URL
	idParam := c.Param("id")
	requestedID, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		c.Abort()
		return
	}

	// Check if authenticated user's ID matches the requested ID
	if user.ID != requestedID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You can only access your own profile",
		})
		c.Abort()
		return
	}

	// User owns this resource, continue to handler
	c.Next()
}
