package tests

import (
	"GoResfulApiPribadi/controllers"
	"GoResfulApiPribadi/repositories"
	"GoResfulApiPribadi/routes"
	"GoResfulApiPribadi/services"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

func SetupTestRouter() *httprouter.Router {
	sqldb := DatabaseTesting()
	categoryRepository := repositories.CategoryRepositoryConstruct()
	categoryServices := services.CategoryServiceConstruct(categoryRepository,sqldb)
	categoryController := controllers.CategoryConstruct(categoryServices)
	return routes.Router(categoryController)
}

func TestGetCategorySuccess(t *testing.T)  {
	router := SetupTestRouter()
	request := httptest.NewRequest(http.MethodGet,"http://localhost:3000/",nil)
	request.Header.Add("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()
	router.ServeHTTP(responseRecorder,request)
	
	buf := new(bytes.Buffer)
	buf.ReadFrom(responseRecorder.Body)

	var MyResult map[string]any
	json.Unmarshal(buf.Bytes(), &MyResult)
	assert.Equal(t,MyResult["Data"].([]interface {})[0].(map[string]any)["Name"],"Tas kerja")
	assert.Equal(t,reflect.TypeOf(MyResult["Data"]).String(),"[]interface {}")
}

func TestGetByIdCategorySuccess(t *testing.T)  {
	router := SetupTestRouter()
	id := strconv.Itoa(6)
	request := httptest.NewRequest(http.MethodGet,"http://localhost:3000/"+ id,nil)
	request.Header.Add("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()
	router.ServeHTTP(responseRecorder,request)
	
	buf := new(bytes.Buffer)
	buf.ReadFrom(responseRecorder.Body)

	var MyResult map[string]any
	json.Unmarshal(buf.Bytes(), &MyResult)
	assert.Equal(t,MyResult["Data"].(map[string]any)["Name"],"Tas kerja")
	assert.Equal(t,reflect.TypeOf(MyResult["Data"]).String(),"map[string]interface {}")
}

func TestCreateCategorySuccess(t *testing.T)  {
	router := SetupTestRouter()
	body := strings.NewReader(`{"Name": "Laptop"}`)
	request := httptest.NewRequest(http.MethodPost,"http://localhost:3000/",body)
	request.Header.Add("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()
	router.ServeHTTP(responseRecorder,request)
	
	buf := new(bytes.Buffer)
	buf.ReadFrom(responseRecorder.Body)

	var MyResult map[string]any
	json.Unmarshal(buf.Bytes(), &MyResult)
	fmt.Println(MyResult)
	assert.Equal(t,MyResult["Data"].(map[string]any)["Name"],"Laptop")
	assert.Equal(t,reflect.TypeOf(MyResult["Data"]).String(),"map[string]interface {}")
}
func TestUpdateCategorySuccess(t *testing.T)  {
	router := SetupTestRouter()
	body := strings.NewReader(`{"Name": "Komputer"}`)
	id := strconv.Itoa(2)
	request := httptest.NewRequest(http.MethodPut,"http://localhost:3000/"+id,body)
	request.Header.Add("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()
	router.ServeHTTP(responseRecorder,request)
	
	buf := new(bytes.Buffer)
	buf.ReadFrom(responseRecorder.Body)

	var MyResult map[string]any
	json.Unmarshal(buf.Bytes(), &MyResult)
	assert.Equal(t,MyResult["Data"].(map[string]any)["Name"],"Komputer")
	assert.Equal(t,reflect.TypeOf(MyResult["Data"]).String(),"map[string]interface {}")
}
func TestDeleteCategorySuccess(t *testing.T)  {
	router := SetupTestRouter()
	id := strconv.Itoa(3)
	request := httptest.NewRequest(http.MethodDelete,"http://localhost:3000/"+id,nil)
	request.Header.Add("Content-Type", "application/json")

	responseRecorder := httptest.NewRecorder()
	router.ServeHTTP(responseRecorder,request)
	
	buf := new(bytes.Buffer)
	buf.ReadFrom(responseRecorder.Body)

	var MyResult map[string]any
	json.Unmarshal(buf.Bytes(), &MyResult)
	assert.Equal(t,MyResult["Data"].(map[string]any)["id"],nil)
	assert.Equal(t,reflect.TypeOf(MyResult["Data"]).String(),"map[string]interface {}")
}