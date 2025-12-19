package initializers

import (
	"go-auth/models"
	"log"
)

func SyncDatabase() {
	err := DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Printf("Migration warning: %v", err)
	}
}
