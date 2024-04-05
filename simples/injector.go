//go:build wireinject
// +build wireinject

package simples

import "github.com/google/wire"

func InitializeService(isError bool) (*SimpleServices, error) {
	wire.Build(NewSimpleRepository, NewSimpleServices)
	return nil, nil
}
