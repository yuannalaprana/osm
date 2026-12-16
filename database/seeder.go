package database

import (
	"log"

	"order-stock-management/models"

	"golang.org/x/crypto/bcrypt"
)

func SeedUsers() {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash seed password: %v", err)
	}

	usernames := []string{"admin", "admin2", "admin3"}

	for _, username := range usernames {
		user := models.User{
			Username: username,
			Password: string(hashedPassword),
			Status:   "active",
		}

		if err := DB.Where(models.User{Username: username}).FirstOrCreate(&user).Error; err != nil {
			log.Fatalf("Failed to seed user %s: %v", username, err)
		}
	}

	log.Println("User seeding completed")
}
