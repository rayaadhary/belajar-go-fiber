package routers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/rayaadhary/belajar-go-fiber/controllers"
)

func RouterApp(c *fiber.App) {
	c.Get("/api/users", controllers.UserControllerShow)
	c.Get("/api/users/:id", controllers.UserControllerGetByID)
	c.Put("/api/users/:id", controllers.UserControllerUpdate)
	c.Post("/api/users", controllers.UserControllerCreate)
}
