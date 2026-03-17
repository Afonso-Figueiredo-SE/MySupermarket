package mysql

import "supermarket/repository"

// CreateItem creates a new item for the given user ID.
func (d *MySqlDB) CreateItem(item *repository.Item) error {

	_, err := d.database.Exec("INSERT INTO `item` (order_id, product_id, quantity, price) VALUES (?, ? , ?, ?)",
		item.OrderID,
		item.ProductID,
		item.Quantity,
		item.Price)
	return err
}

// UpdateItem updates the quantity and price of an existing item.
func (d *MySqlDB) UpdateItem(orderID, productID int32, item *repository.Item) error {

	_, err := d.database.Exec("UPDATE `item` SET quantity = ?, price = ? WHERE order_id = ? AND product_id = ?",
		item.Quantity,
		item.Price,
		orderID,
		productID)
	return err
}

// DeleteItem deletes an item by orderID and productID.
func (d *MySqlDB) DeleteItem(orderID, productID int32) error {

	_, err := d.database.Exec("DELETE FROM `item` WHERE order_id = ? AND product_id = ?", orderID, productID)
	return err
}

// GetItemsByOrderID retrieves all items for a specific order ID.
func (d *MySqlDB) GetItemsByOrderID(orderID int32) ([]*repository.Item, error) {

	rows, err := d.database.Query("SELECT product_id, quantity, price FROM `item` WHERE order_id = ?", orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*repository.Item

	// Go through each row and scan the data into the new Item
	for rows.Next() {

		var item = &repository.Item{}

		err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}

// GetItemsByOrderIDAndProductID retrieves an items for a specific order ID and product ID.
func (d *MySqlDB) GetItemsByOrderIDAndProductID(orderID, productID int32) (*repository.Item, error) {

	row := d.database.QueryRow("SELECT quantity, price FROM `item` WHERE order_id = ? AND product_id = ?", orderID, productID)

	var item = &repository.Item{}

	err := row.Scan(&item.Quantity, &item.Price)
	if err != nil {
		return nil, err
	}

	return item, nil
}
