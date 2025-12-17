package route

import (
	"uas_backend_go/app/service"

	"github.com/gofiber/fiber/v2"
)

func Register(app fiber.Router) {

	userService := service.NewUserService()

	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "pong",
		})
	})

	app.Get("/users", userService.GetAll)
}
