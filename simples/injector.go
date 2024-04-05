//go:build wireinject
// +build wireinject

package simples

import "github.com/google/wire"

func InitializeService(isError bool) (*SimpleServices, error) {
	wire.Build(NewSimpleRepository, NewSimpleServices)
	return nil, nil
}

func InitializeDatabase() *DatabaseRepository {
	wire.Build(NewDatabasePostgreSQL, NewDatabaseMongoDb, NewDatabaseRepository)
	return nil
}
