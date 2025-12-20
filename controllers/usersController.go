package controllers

import (
	"go-auth/initializers"
	"go-auth/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

func Signup(c *gin.Context) {
	// Get email and password from request body
	var body struct {
		Email    string
		Password string
	}

	if c.Bind(&body) != nil {
		c.JSON(400, gin.H{
			"error": "Failed to read body", //http .StatusBadRequest
		})
		return
	}

	// Hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Failed to hash password",
		})
		return
	}

	// Create the user
	user := models.User{Email: body.Email, Password: string(hash)}
	result := initializers.DB.Create(&user)

	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": "Failed to create user",
		})
		return
	}

	// Respond
	c.JSON(200, gin.H{ //http.StatusOk
		"message": "User created successfully",
	})
}

func Login(c *gin.Context) {
	// Get email and password from request body
	var body struct {
		Email    string
		Password string
	}

	if c.Bind(&body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read body",
		})
		return
	}

	// Get the user and pass
	var user models.User
	initializers.DB.First(&user, "email = ?", body.Email)

	//look up requested user
	if user.ID.String() == "00000000-0000-0000-0000-000000000000" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid email or password",
		})
		return
	}

	// compare sent in pass with saved user pass hash
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid email or password",
		})
		return
	}

	// generate a jwt auth_token
	auth_token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID.String(),
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	// Sign and get the complete encoded token as a string using the secret key
	tokenString, err := auth_token.SignedString([]byte(os.Getenv("SECRET")))

	// sent it back
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to Create Token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"auth_token": tokenString,
	})

}

func Validate(c *gin.Context) {
	// Get authenticated user from context (set by RequireAuth middleware)
	userInterface, _ := c.Get("user")
	user := userInterface.(models.User)

	// Return user info to confirm authentication
	c.JSON(http.StatusOK, gin.H{
		"message": "User Logged In",
		"user": gin.H{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
	})
}
