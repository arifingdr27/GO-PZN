package main

import (
	"bytes"
	_ "embed"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestHttpRequest(t *testing.T) {
	app.Get("/request", func(c *fiber.Ctx) error {
		data := c.GetReqHeaders()
		lastname := c.Cookies("lastname")
		return c.SendString("Hello " + data["Firstname"][0] + " " + lastname)
	})

	// http.Request
	req := httptest.NewRequest("GET", "/request", nil)
	req.Header.Set("firstname", "azriel")
	req.AddCookie(&http.Cookie{
		Name:  "lastname",
		Value: "rafiq",
	})

	// http.Response
	resp, _ := app.Test(req)
	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "Hello azriel rafiq", string(bytes))
}

func TestRouteParameter(t *testing.T) {
	app.Get("/users/:userid/order/:orderid", func(c *fiber.Ctx) error {
		userid := c.Params("userid")
		orderid := c.Params("orderid")
		return c.SendString("get order " + orderid + " from user " + userid)
	})

	// http.Request
	req := httptest.NewRequest("GET", "/users/arifin/order/1", nil)

	// http.Response
	resp, _ := app.Test(req)
	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "get order 1 from user arifin", string(bytes))
}

func TestFormRequest(t *testing.T) {
	app.Post("/hello", func(c *fiber.Ctx) error {
		name := c.FormValue("name")
		return c.SendString("hello " + name)
	})

	// http.Request
	body := strings.NewReader("name=arifin")
	req := httptest.NewRequest("POST", "/hello", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// http.Response
	resp, _ := app.Test(req)
	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "hello arifin", string(bytes))
}

//go:embed source/contoh.txt
var fileContoh []byte

func TestFormUpload(t *testing.T) {
	app.Post("/upload", func(c *fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			panic(err)
		}
		err = c.SaveFile(file, "./source/"+file.Filename)
		if err != nil {
			return err
		}

		return c.SendString("Upload Success")
	})

	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	file, err := writer.CreateFormFile("file", "contoh.txt")
	assert.Nil(t, err)
	file.Write(fileContoh)
	writer.Close()

	request := httptest.NewRequest("POST", "/upload", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Upload Success", string(bytes))
}
