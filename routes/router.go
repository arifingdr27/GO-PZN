package routes

import (
	"GoResfulApiPribadi/controllers"

	"github.com/julienschmidt/httprouter"
)

func Router(categoryController controllers.CategoryController)*httprouter.Router {
	router := httprouter.New()
	router.GET("/", categoryController.Get)
	router.GET("/:id", categoryController.GetById)
	router.POST("/", categoryController.Insert)
	router.PUT("/:id", categoryController.Update)
	router.DELETE("/:id", categoryController.Delete)

	return router
}
