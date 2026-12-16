package services

import (
	"errors"
	"strings"

	"order-stock-management/models"
	"order-stock-management/repositories"

	"gorm.io/gorm"
)

var (
	ErrProductNotFound     = errors.New("product not found")
	ErrInvalidProductInput = errors.New("invalid product input")
)

type CreateProductInput struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

type UpdateProductInput struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price"`
	Stock *int     `json:"stock"`
}

type ProductService interface {
	GetProducts() ([]models.Product, error)
	GetProductByID(id uint) (*models.Product, error)
	CreateProduct(input CreateProductInput) (*models.Product, error)
	UpdateProduct(id uint, input UpdateProductInput) (*models.Product, error)
}

type productService struct {
	productRepository repositories.ProductRepository
}

func NewProductService(productRepository repositories.ProductRepository) ProductService {
	return &productService{productRepository: productRepository}
}

func (s *productService) GetProducts() ([]models.Product, error) {
	return s.productRepository.FindAll()
}

func (s *productService) GetProductByID(id uint) (*models.Product, error) {
	product, err := s.productRepository.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

func (s *productService) CreateProduct(input CreateProductInput) (*models.Product, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || input.Price < 0 || input.Stock < 0 {
		return nil, ErrInvalidProductInput
	}

	product := &models.Product{
		Name:  name,
		Price: input.Price,
		Stock: input.Stock,
	}

	if err := s.productRepository.Create(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) UpdateProduct(id uint, input UpdateProductInput) (*models.Product, error) {
	product, err := s.GetProductByID(id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidProductInput
		}
		product.Name = name
	}
	if input.Price != nil {
		if *input.Price < 0 {
			return nil, ErrInvalidProductInput
		}
		product.Price = *input.Price
	}
	if input.Stock != nil {
		if *input.Stock < 0 {
			return nil, ErrInvalidProductInput
		}
		product.Stock = *input.Stock
	}

	if err := s.productRepository.Update(product); err != nil {
		return nil, err
	}
	return product, nil
}
