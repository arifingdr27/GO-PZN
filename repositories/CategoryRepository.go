package repositories

import (
	"GoResfulApiPribadi/model"
	"context"
	"database/sql"
)

type CategoryRepository interface {
	Get(ctx context.Context, sqltx *sql.Tx) []model.Category
	GetById(ctx context.Context, sqlTx *sql.Tx, id int) model.Category
	Insert(ctx context.Context, sqltx *sql.Tx, category *model.Category) *model.Category
	Update(ctx context.Context, sqltx *sql.Tx, category *model.Category) *model.Category
	Delete(ctx context.Context, sqltx *sql.Tx, id int)
}
