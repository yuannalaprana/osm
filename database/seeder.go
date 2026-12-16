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

func SeedProducts() {
	products := []models.Product{
		{Name: "Table", Price: 200, Stock: 20},
		{Name: "Chair", Price: 100, Stock: 40},
		{Name: "Sofa", Price: 500, Stock: 15},
		{Name: "TV", Price: 400, Stock: 25},
		{Name: "Bed", Price: 600, Stock: 10},
	}

	for _, product := range products {
		if err := DB.Where(models.Product{Name: product.Name}).FirstOrCreate(&product).Error; err != nil {
			log.Fatalf("Failed to seed product %s: %v", product.Name, err)
		}
	}

	log.Println("Product seeding completed")
}
