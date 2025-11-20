package config

import (
	"TUGAS_CRUD/route"
	"github.com/gofiber/fiber/v2"
)

func NewApp() *fiber.App {
	app := fiber.New()
	route.SetupRoutes(app)
	return app
}
