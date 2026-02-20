package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	if err := app.Listen(":3001"); err != nil {
		log.Fatalf("Aplicação não subiu. Err=%v", err.Error())
	}
}
