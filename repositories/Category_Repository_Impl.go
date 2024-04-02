package repositories

import (
	"GoResfulApiPribadi/helpers"
	"GoResfulApiPribadi/model"
	"context"
	"database/sql"
)

type CategoryRepositoryImpl struct {
}

func CategoryRepositoryConstruct() CategoryRepository {
	return &CategoryRepositoryImpl{}
}

func (repository *CategoryRepositoryImpl) Get(ctx context.Context, sqltx *sql.Tx) []model.Category {
	var categories []model.Category
	sqlRow, err := sqltx.QueryContext(ctx, "SELECT * FROM Category")
	helpers.PanicIfError(err)
	for sqlRow.Next() {
		var category model.Category
		if err := sqlRow.Scan(&category.Id, &category.Name); err != nil {
			panic(err.Error())
		}
		categories = append(categories, category)
	}
	return categories
}

func (repository *CategoryRepositoryImpl) GetById(ctx context.Context, sqlTx *sql.Tx, id int) model.Category {
	var category model.Category
	sqlRow, err := sqlTx.QueryContext(ctx, "SELECT * FROM Category where id = ?", id)
	helpers.PanicIfError(err)
	for sqlRow.Next() {
		if err := sqlRow.Scan(&category.Id, &category.Name); err != nil {
			helpers.PanicIfError(err)
		}
	}
	return category
}

func (repository *CategoryRepositoryImpl) Insert(ctx context.Context, sqltx *sql.Tx, category *model.Category) *model.Category {
	result, err := sqltx.ExecContext(ctx, "INSERT INTO Category(Name) VALUES(?)", category.Name)
	helpers.PanicIfError(err)
	id, err := result.LastInsertId()
	helpers.PanicIfError(err)
	category.Id = int(id)
	return category

}

func (repository *CategoryRepositoryImpl) Update(ctx context.Context, sqltx *sql.Tx, category *model.Category) *model.Category {
	_, err := sqltx.ExecContext(ctx, "UPDATE Category SET Name = (?) where id = (?)", category.Name, category.Id)
	helpers.PanicIfError(err)
	return category
}

func (repository *CategoryRepositoryImpl) Delete(ctx context.Context, sqltx *sql.Tx, id int) {
	_, err := sqltx.ExecContext(ctx, "DELETE FROM Category where id = (?)", id)
	helpers.PanicIfError(err)
}
