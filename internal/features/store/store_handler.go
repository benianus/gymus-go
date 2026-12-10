package store

import (
	"github.com/go-playground/validator/v10"
)

type StoreHandler struct {
	service  *StoreService
	validate *validator.Validate
}

func NewStoreHandler(s *StoreService, v *validator.Validate) *StoreHandler {
	return &StoreHandler{
		service:  s,
		validate: v,
	}
}

