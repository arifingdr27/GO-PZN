package services

import (
	"GoResfulApiPribadi/model"
	"context"
)

type CategoryService interface {
	Get(ctx context.Context) []model.Category
	GetById(ctx context.Context, id int) model.Category
	Insert(ctx context.Context, category *model.Category) *model.Category
	Update(ctx context.Context, category *model.Category) *model.Category
	Delete(ctx context.Context, id int)
}
