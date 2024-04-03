package main

import (
	"GoResfulApiPribadi/app"
	"GoResfulApiPribadi/controllers"
	"GoResfulApiPribadi/repositories"
	"GoResfulApiPribadi/routes"
	"GoResfulApiPribadi/services"
	"net/http"
)

func main() {
	DB := app.Database()

	categoryRepository := repositories.CategoryRepositoryConstruct()
	categoryServices := services.CategoryServiceConstruct(categoryRepository, DB)
	categoryController := controllers.CategoryConstruct(categoryServices)
	// categoryController2 := con /

	router := routes.Router(categoryController)
	http.ListenAndServe(":8080", router)

}
