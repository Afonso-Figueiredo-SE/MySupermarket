package service

import (
	"errors"
	"supermarket/handler/request"
	"supermarket/internal/util"
	"supermarket/repository"
)

// CreateProduct verified the product price and creates a new product
func (s *Service) CreateProduct(req *request.CreateProductRequest) error {

	if !util.ValidatePrice(req.Price) {
		return errors.New("invalid product price")
	}

	var product = &repository.Product{
		Name:  req.Name,
		Price: req.Price,
	}

	err := s.databaseDriver.CreateProduct(product)
	if err != nil {
		return errors.New("Could not create product")
	}
	return nil
}

// UpdateProduct verifies the product price and updates an existing product
func (s *Service) UpdateProduct(productID int32, req *request.UpdateProductRequest) error {

	if !util.ValidatePrice(req.Price) {
		return errors.New("invalid product price")
	}

	var product = &repository.Product{
		Name:  req.Name,
		Price: req.Price,
	}

	err := s.databaseDriver.UpdateProduct(productID, product)
	if err != nil {
		return errors.New("Could not update product")
	}
	return nil
}

// DeleteProduct removes a product by its ID
func (s *Service) DeleteProduct(productID int32) error {

	err := s.databaseDriver.DeleteProduct(productID)
	if err != nil {
		return errors.New("Could not delete product")
	}
	return nil
}

// GetProducts retrieves all products
func (s *Service) GetProducts() ([]*request.GetProductResponse, error) {

	products, err := s.databaseDriver.GetProducts()
	if err != nil {
		return nil, errors.New("Could not find products")
	}

	var productsResponse = []*request.GetProductResponse{}
	for _, product := range products {

		newProduct := &request.GetProductResponse{
			ID:            product.ID,
			Name:          product.Name,
			Price:         product.Price,
			StockQuantity: product.StockQuantity,
		}

		productsResponse = append(productsResponse, newProduct)
	}

	return productsResponse, nil
}
