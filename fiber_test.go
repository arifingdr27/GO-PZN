package main

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

var app = fiber.New()

func TestApp(t *testing.T) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	// http.Request
	req := httptest.NewRequest("GET", "/", nil)

	// http.Response
	resp, _ := app.Test(req)

	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "Hello, World!", string(bytes))
}

func TestCtx(t *testing.T) {
	app.Get("/hello", func(c *fiber.Ctx) error {
		name := c.Query("name", "guest")
		return c.SendString("Hello " + name)
	})

	// http.Request
	req := httptest.NewRequest("GET", "/hello?name=arifin", nil)

	// http.Response
	resp, _ := app.Test(req)
	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "Hello arifin", string(bytes))

	// http.Request
	req = httptest.NewRequest("GET", "/hello", nil)

	// http.Response
	resp, _ = app.Test(req)
	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ = io.ReadAll(resp.Body)
	assert.Equal(t, "Hello guest", string(bytes))
}
