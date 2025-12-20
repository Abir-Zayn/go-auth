package controllers

import (
	"go-auth/initializers"
	"go-auth/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetUser(c *gin.Context) {
	// Get user ID from URL parameter
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	// Find user by ID
	var user models.User
	result := initializers.DB.First(&user, "id = ?", id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	// Return user profile
	c.JSON(http.StatusOK, gin.H{
		"id":           user.ID,
		"email":        user.Email,
		"name":         user.Name,
		"facebook_url": user.FacebookURL,
		"linkedin_url": user.LinkedinURL,
		"created_at":   user.CreatedAt,
		"updated_at":   user.UpdatedAt,
	})
}

func UpdateProfile(c *gin.Context) {
	// Get user ID from URL parameter
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID format",
		})
		return
	}

	// Get update data from request body
	var body struct {
		Name        string `json:"name"`
		FacebookURL string `json:"facebook_url"`
		LinkedinURL string `json:"linkedin_url"`
	}

	if c.Bind(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read body",
		})
		return
	}

	// Find user by ID
	var user models.User
	result := initializers.DB.First(&user, "id = ?", id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	// Update user fields
	updates := make(map[string]interface{})
	if body.Name != "" {
		updates["name"] = body.Name
	}
	if body.FacebookURL != "" {
		updates["facebook_url"] = body.FacebookURL
	}
	if body.LinkedinURL != "" {
		updates["linkedin_url"] = body.LinkedinURL
	}

	// Apply updates
	if len(updates) > 0 {
		result = initializers.DB.Model(&user).Updates(updates)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to update profile",
			})
			return
		}
	}

	// Return updated user profile
	c.JSON(http.StatusOK, gin.H{
		"message":      "Profile updated successfully",
		"id":           user.ID,
		"email":        user.Email,
		"name":         user.Name,
		"facebook_url": user.FacebookURL,
		"linkedin_url": user.LinkedinURL,
		"updated_at":   user.UpdatedAt,
	})
}
