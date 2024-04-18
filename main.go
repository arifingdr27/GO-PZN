package main

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	app.Use("/api", func(ctx *fiber.Ctx) error {
		fmt.Println("i'm middleware before processing request")
		err := ctx.Next()
		fmt.Println("i'm middleware after processing request")
		return err
	})

	app.Get("/api/hai", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	err := app.Listen(":3000")
	if err != nil {
		panic(err)
	}
}
