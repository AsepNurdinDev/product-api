package service

import (
	"errors"
	"product-api/internal/domain"
	"product-api/internal/repository"
)

type ProductService interface {
	Create(p domain.Product) (domain.Product, error)
	GetAll() ([]domain.Product, error)
	GetByID(id int) (domain.Product, error)
	Update(p domain.Product) error
	Delete(id int) error
}

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{productRepo: repo}
}

func (s *productService) Create(p domain.Product) (domain.Product, error) {
	if p.Name == "" {
		return p, errors.New("nama produk tidak boleh kosong")
	}

	if p.Price <= 0 {
		return p, errors.New("harga produk tidak valid")
	}

	return s.productRepo.Create(p)
}

func (s *productService) GetAll() ([]domain.Product, error) {
	return s.productRepo.FindAll()
}

func (s *productService) GetByID(id int) (domain.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *productService) Update(p domain.Product) error {
	if p.ID == 0 {
		return errors.New("id produk tidak valid")
	}

	return s.productRepo.Update(p)
}

func (s *productService) Delete(id int) error {
	return s.productRepo.Delete(id)
}
