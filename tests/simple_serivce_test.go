package tests

import (
	"GoRestfulApi/simples"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimpleServiceError(t *testing.T) {
	simpleService, err := simples.InitializeService(true)
	assert.Error(t, err)
	assert.Nil(t, simpleService)
}

func TestSimpleServiceSuccess(t *testing.T) {
	simpleService, err := simples.InitializeService(false)
	assert.NoError(t, err)
	assert.NotNil(t, simpleService)
}

func TestSimpleDatabase(t *testing.T) {
	// simpleService := simples.Ini
	simples.InitializeDatabase()
}

func TestSimpleFoobar(t *testing.T) {
	// simples.NewFoobarService()
}
