package migration

import (
	"fmt"

	"github.com/rayaadhary/belajar-go-fiber/database"
	"github.com/rayaadhary/belajar-go-fiber/models/entity"
)

func RunMigrate() {
	err := database.DB.AutoMigrate(&entity.User{})

	if err != nil {
		panic(err)
	}
	fmt.Println("success to migrate")
}
