package tests

import (
	"GoRestfulApi/simples"
	"fmt"
	"testing"
)

func TestSimpleService(t *testing.T) {
	simpleService := simples.InitializeService()
	fmt.Println(simpleService.SimpleRepository)
}
