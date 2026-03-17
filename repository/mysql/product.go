package mysql

import (
	"supermarket/repository"
)

// CreateProduct adds a new product to the database
func (d *MySqlDB) CreateProduct(product *repository.Product) error {

	_, err := d.database.Exec("INSERT INTO product (name, price) VALUES (?, ?)", product.Name, product.Price)
	return err
}

// UpdateProduct modifies an existing product in the database
func (d *MySqlDB) UpdateProduct(productID int32, product *repository.Product) error {

	_, err := d.database.Exec("UPDATE product SET name = ?, price = ? WHERE id = ?", product.Name, product.Price, productID)
	return err
}

// DeleteProduct removes a product from the database
func (d *MySqlDB) DeleteProduct(productID int32) error {

	_, err := d.database.Exec("DELETE FROM product WHERE id = ?", productID)
	return err
}

// GetProducts retrieves all products from the database
func (d *MySqlDB) GetProducts() ([]*repository.Product, error) {

	rows, err := d.database.Query("SELECT id, name, price, stock_quantity FROM product")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*repository.Product

	// Go through each row and scan the data into the new Product
	for rows.Next() {

		var product = &repository.Product{}

		err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.StockQuantity)
		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, nil
}

// GetProductByID retrieve a product by id
func (d *MySqlDB) GetProductByID(productID int32) (*repository.Product, error) {

	row := d.database.QueryRow("SELECT name, price FROM product WHERE id = ?", productID)

	var product = &repository.Product{}

	err := row.Scan(&product.Name, &product.Price)
	if err != nil {
		return nil, err
	}

	return product, nil
}
