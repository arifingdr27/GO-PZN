package controllers

import (
	"GoResfulApiPribadi/helpers"
	"GoResfulApiPribadi/model"
	"GoResfulApiPribadi/services"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

type CategoryControllerImpl struct {
	CategoryService services.CategoryService
}

func CategoryConstruct(service services.CategoryService) CategoryController {
	return &CategoryControllerImpl{
		CategoryService: service,
	}
}

func (CategoryControllerImpl *CategoryControllerImpl) Get(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	categories := CategoryControllerImpl.CategoryService.Get(r.Context())
	result := map[string]any{
		"Data": categories,
	}
	helpers.JsonResponse(w, result)
}

func (CategoryControllerImpl *CategoryControllerImpl) GetById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id, _ := strconv.Atoi(params.ByName("id"))
	category := CategoryControllerImpl.CategoryService.GetById(r.Context(), id)
	if category.Id == 0 {
		result := map[string]any{
			"Data": model.Category{
				Id:   0,
				Name: "",
			},
		}
		w.WriteHeader(http.StatusNotFound)
		helpers.JsonResponse(w, result)
		return
	}
	result := map[string]any{
		"Data": category,
	}
	helpers.JsonResponse(w, result)
}

func (CategoryControllerImpl *CategoryControllerImpl) Insert(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var category model.Category
	err := json.NewDecoder(r.Body).Decode(&category)
	helpers.PanicIfError(err)
	modelCategory := CategoryControllerImpl.CategoryService.Insert(r.Context(), &category)
	result := map[string]any{
		"Data": modelCategory,
	}
	helpers.JsonResponse(w, result)
}

func (CategoryControllerImpl *CategoryControllerImpl) Update(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	var category model.Category
	err := json.NewDecoder(r.Body).Decode(&category)
	helpers.PanicIfError(err)
	number, err := strconv.Atoi(params.ByName("id"))
	helpers.PanicIfError(err)
	category.Id = number
	fmt.Println(category)
	modelCategory := CategoryControllerImpl.CategoryService.Update(r.Context(), &category)
	result := map[string]any{
		"Data": modelCategory,
	}
	helpers.JsonResponse(w, result)
}

func (CategoryControllerImpl *CategoryControllerImpl) Delete(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id := params.ByName("id")
	number, _ := strconv.Atoi(id)
	category := CategoryControllerImpl.CategoryService.GetById(r.Context(), number)
	if category.Id == 0 {
		result := map[string]any{
			"Data": model.Category{
				Id:   0,
				Name: "",
			},
		}
		w.WriteHeader(http.StatusNotFound)
		helpers.JsonResponse(w, result)
		return
	}
	number, _ = strconv.Atoi(id)
	CategoryControllerImpl.CategoryService.Delete(r.Context(), number)
	result := map[string]any{
		"Data": model.Category{
			Id:   0,
			Name: "",
		},
	}
	helpers.JsonResponse(w, result)
}
