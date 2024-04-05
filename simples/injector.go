//go:build wireinject
// +build wireinject

package simples

import "github.com/google/wire"

func InitializeService() *SimpleServices {
	wire.Build(NewSimpleRepository, NewSimpleServices)
	return nil
}
