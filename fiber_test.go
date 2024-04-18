package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

var app = fiber.New(fiber.Config{
	ErrorHandler: func(c *fiber.Ctx, err error) error {
		c.Status(fiber.StatusInternalServerError)
		return c.SendString("Error : " + err.Error())
	},
})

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
	// file.Write([]byte("arifin ganteng"))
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

type Login struct {
	Username string
	Password string
}

func TestRequestBody(t *testing.T) {
	app.Post("/login", func(c *fiber.Ctx) error {
		var bodyJson map[string]any
		name := c.Body()
		bodyStruct := new(Login)
		json.Unmarshal(name, &bodyJson)
		json.Unmarshal(name, bodyStruct)
		return c.SendString("hello " + bodyStruct.Username)
	})
	// http.Request
	body := strings.NewReader(`{"username":"arifin","password":"arifin"}`)
	req := httptest.NewRequest("POST", "/login", body)
	req.Header.Set("Content-Type", "application/json")

	// http.Response
	resp, _ := app.Test(req)
	assert.Equal(t, resp.StatusCode, 200)
	bytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "hello arifin", string(bytes))
}

type RegisterRequest struct {
	Username string `json:"username" xml:"username" form:"username"`
	Password string `json:"password" xml:"password" form:"password"`
	Name     string `json:"name" xml:"name" form:"name"`
}

func TestBodyParser(t *testing.T) {
	app.Post("/register", func(ctx *fiber.Ctx) error {
		request := new(RegisterRequest)
		err := ctx.BodyParser(request)
		if err != nil {
			return nil
		}

		return ctx.SendString("Register Success " + request.Username)
	})
}

func TestBodyParserJSON(t *testing.T) {
	TestBodyParser(t)

	body := strings.NewReader(`{"username":"Eko", "password":"rahasia", "name":"Eko Khannedy"}`)
	request := httptest.NewRequest("POST", "/register", body)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Register Success Eko", string(bytes))
}

func TestBodyParserForm(t *testing.T) {
	TestBodyParser(t)

	body := strings.NewReader(`username=Eko&password=rahasia&name=Eko+Khannedy`)
	request := httptest.NewRequest("POST", "/register", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Register Success Eko", string(bytes))
}

func TestBodyParserXML(t *testing.T) {
	TestBodyParser(t)

	body := strings.NewReader(
		`<body>
			<username>Eko</username>
			<password>rahasia</password>
			<name>Eko Khannedy</name>
		</body>
		`)
	request := httptest.NewRequest("POST", "/register", body)
	request.Header.Set("Content-Type", "application/xml")
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Register Success Eko", string(bytes))
}

func TestResponseJson(t *testing.T) {
	app.Get("/user", func(c *fiber.Ctx) error {
		return c.JSON(map[string]interface{}{
			"username": "nrarivin",
			"name":     "arifin",
		})
	})

	request := httptest.NewRequest("GET", "/user", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, `{"name":"arifin","username":"nrarivin"}`, string(bytes))
}

func TestDownloadFile(t *testing.T) {
	app.Get("/download", func(c *fiber.Ctx) error {
		return c.Download("./source/contoh.txt", "contoh.txt")
	})

	request := httptest.NewRequest("GET", "/download", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)
	assert.Equal(t, `attachment; filename="contoh.txt"`, response.Header.Get("Content-Disposition"))

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, `arifin ganteng`, string(bytes))
}

func TestRoutingGroup(t *testing.T) {
	helloworld := func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello World")
	}

	api := app.Group("/api")
	api.Get("hello", helloworld)
	api.Get("world", helloworld)

	web := app.Group("/web")
	web.Get("hello", helloworld)
	web.Get("world", helloworld)

	request := httptest.NewRequest("GET", "/api/hello", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, `Hello World`, string(bytes))
}

func TestStatic(t *testing.T) {
	app.Static("/public", "./source")

	request := httptest.NewRequest("GET", "/public/contoh.txt", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 200, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, `arifin ganteng`, string(bytes))
}

func TestErrorHandler(t *testing.T) {
	app.Get("/error", func(c *fiber.Ctx) error {
		return errors.New("ups")
	})

	request := httptest.NewRequest("GET", "/error", nil)
	response, err := app.Test(request)
	assert.Nil(t, err)
	assert.Equal(t, 500, response.StatusCode)

	bytes, err := io.ReadAll(response.Body)
	assert.Nil(t, err)
	assert.Equal(t, "Error : ups", string(bytes))
}

func TestHttpClient(t *testing.T) {
	a := fiber.AcquireAgent()
	req := a.Request()
	req.Header.SetMethod("GET")
	req.SetRequestURI("https://jsonplaceholder.typicode.com/todos/1")

	if err := a.Parse(); err != nil {
		panic(err)
	}
	data := map[string]any{}
	code, body, errs := a.Bytes()
	err := json.Unmarshal(body, &data)
	if err != nil {
		panic(err)
	}
	fmt.Println(code)
	fmt.Println(string(body))
	fmt.Println(errs)
	fmt.Println(data)
	bytejson, _ := json.Marshal(data)
	fmt.Println(string(bytejson))
}
