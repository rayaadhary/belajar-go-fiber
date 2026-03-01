package controllers

import (
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/rayaadhary/belajar-go-fiber/database"
	"github.com/rayaadhary/belajar-go-fiber/models/entity"
	"github.com/rayaadhary/belajar-go-fiber/models/req"
)

func UserControllerShow(c fiber.Ctx) error {
	var users []entity.User

	err := database.DB.Find(&users).Error

	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"message": "system error",
		})
	}

	return c.JSON(users)
}

func UserControllerCreate(c fiber.Ctx) error {
	user := new(req.UserReq)

	if err := c.Bind().Body(user); err != nil {
		return err
	}

	validation := validator.New()
	if err := validation.Struct(user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	newUser := entity.User{
		Name:  user.Name,
		Email: user.Email,
	}

	if err := database.DB.Create(&newUser).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "failed created new user",
		})
	}

	return c.JSON(fiber.Map{
		"message": "succes created new user",
		"data":    newUser,
	})
}

func UserControllerGetByID(c fiber.Ctx) error {
	var user []entity.User
	id := c.Params("id")

	if id == "" {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Id tidak boleh kosong",
		})
		return nil
	}

	if err := database.DB.Where("id = ?", id).First(&user).Error; err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Data user tidak ditemukan",
		})
		return nil
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "berhasil mengambil data user",
		"data":    user,
	})

}

func UserControllerUpdate(c fiber.Ctx) error {
	id := c.Params("id")
	userReq := new(req.UserReq)
	var user entity.User

	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Id tidak boleh kosong",
		})
	}

	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Data user tidak ditemukan",
		})
	}

	if err := c.Bind().Body(userReq); err != nil {
		return err
	}

	validation := validator.New()
	if err := validation.Struct(userReq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	user.Name = userReq.Name
	user.Email = userReq.Email

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal mengupdate data",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "berhasil mengupdate data",
		"data":    user,
	})
}
