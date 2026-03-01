package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/rayaadhary/belajar-go-fiber/database"
	"github.com/rayaadhary/belajar-go-fiber/database/migration"
	"github.com/rayaadhary/belajar-go-fiber/routers"
)

func main() {
	database.ConnectDB()
	migration.RunMigrate()
	app := fiber.New()

	routers.RouterApp(app)

	app.Listen(":8000")

}
