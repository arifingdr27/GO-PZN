//go:build wireinject
// +build wireinject

package main

import (
	"GoRestfulApi/app"
	"GoRestfulApi/controller"
	"GoRestfulApi/repositories"
	"GoRestfulApi/routes"
	"GoRestfulApi/services"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
)

var categorySet = wire.NewSet(
	repositories.NewCategoryRepository,
	wire.Bind(new(repositories.CategoryRepository), new(*repositories.CategoryRepositoryImpl)),
	services.NewCategoryService,
	wire.Bind(new(services.CategoryService), new(*services.CategoryServiceImpl)),
	controller.NewCategoryController,
	wire.Bind(new(controller.CategoryController), new(*controller.CategoryControllerImpl)),
)

var validatorSet = wire.NewSet(
	validator.New,
	wire.Value([]validator.Option{}), // Provide an empty slice of options
)

func InitializeServer() *http.Server {
	wire.Build(
		app.NewDB,
		validatorSet,
		categorySet,
		routes.Router,
		NewServer,
	)
	return nil
}
