// go:build wireinject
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

// func InitializeHelloServiceWrong() *HelloService {
// 	wire.Build(NewHeloService, NewSayHelloImpl)
// 	return nil
// }

var helloSet = wire.NewSet(
	NewSayHelloImpl,
	wire.Bind(new(SayHello), new(*SayHelloImpl)),
)

func InitializeHelloService() *HelloService {
	wire.Build(helloSet, NewHeloService)
	return nil
}

var fooBarSet = wire.NewSet(
	NewFoo,
	NewBar,
)

func InitializeFooBarProvider() *FooBar {
	wire.Build(fooBarSet, wire.Struct(new(FooBar), "Foo", "Bar"))
	return nil
}
