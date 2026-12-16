package routes

import (
	"order-stock-management/database"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App) {
	app.Get("/health", func(c *fiber.Ctx) error {
		sqlDB, err := database.DB.DB()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "error": err.Error()})
		}
		if err := sqlDB.Ping(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "error", "error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ok"})
	})
}
