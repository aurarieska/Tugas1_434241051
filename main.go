package main

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	fmt.Println("1. Hello world!")

	Variabel()

	Pointer()

	Struct()

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hallo world!")
	})

	fmt.Println("\nServer berjalan di http://localhost:8080")

	app.Listen(":8080")
}