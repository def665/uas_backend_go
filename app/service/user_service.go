package service

import "github.com/gofiber/fiber/v2"

type UserService struct {
}

func NewUserService() *UserService {
	return &UserService{}
}

func (s *UserService) GetAll(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "user service OK",
	})
}
