package simples

import "errors"

type SimpleRepository struct {
	Error bool
}

func NewSimpleRepository(isError bool) *SimpleRepository {
	return &SimpleRepository{
		Error: isError,
	}
}

type SimpleServices struct {
	*SimpleRepository
}

func NewSimpleServices(repository *SimpleRepository) (*SimpleServices, error) {
	if repository.Error {
		return nil, errors.New("failed to create service")
	} else {
		return &SimpleServices{
			SimpleRepository: repository,
		}, nil
	}
}
