package main

import (
	"log"
	"os"

	"order-stock-management/database"
	"order-stock-management/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	database.Connect()
	database.SeedUsers()
	database.SeedProducts()

	app := fiber.New(fiber.Config{
		AppName: "Order & Stock Management API",
	})

	app.Use(recover.New())
	app.Use(logger.New())

	routes.Register(app)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server listening on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}
