package routes

import (
	"GoResfulApiPribadi/controllers"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func Router(categoryController controllers.CategoryController) {
	router := httprouter.New()
	router.GET("/", categoryController.Get)
	router.GET("/:id", categoryController.GetById)
	router.POST("/", categoryController.Insert)
	router.PUT("/:id", categoryController.Update)
	router.DELETE("/:id", categoryController.Delete)

	http.ListenAndServe(":8080", router)

}
