package controllers

import (
	"github.com/gofiber/fiber/v2"
)

func Index(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"msg": "Hello From Fiber!!!"})
}

func Info(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"name": "TaparovV"})
}
