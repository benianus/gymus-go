package store

import "github.com/benianus/gymus-go/internal/config"

type StoreService struct {
	cfg *config.ApiConfig
}

func NewStoreService(cfg *config.ApiConfig) *StoreService {
	return &StoreService{
		cfg: cfg,
	}
}

func (s *StoreService) GetAllProducts() {}

func (s *StoreService) GetProductById() {}

func (s *StoreService) CreateProduct() {}

func (s *StoreService) CreateSale() {}
