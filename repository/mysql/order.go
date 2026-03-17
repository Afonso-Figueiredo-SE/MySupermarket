package mysql

import (
	"supermarket/repository"
)

// CreateOrder creates a new order for the given user ID.
func (d *MySqlDB) CreateOrder(order *repository.Order) error {

	_, err := d.database.Exec("INSERT INTO `order` (user_id) VALUES (?)", order.UserID)
	return err
}

// UpdateOrderStateByIDAndUserID updates the state of an existing order.
func (d *MySqlDB) UpdateOrderStateByIDAndUserID(orderID int32, userID int32, state repository.StateType) error {

	_, err := d.database.Exec("UPDATE `order` SET  state = ? WHERE id = ? AND user_id = ?", state, orderID, userID)
	return err
}

// DeleteOrderByIDAndUserID deletes an order by ID and user ID.
func (d *MySqlDB) DeleteOrderByIDAndUserID(orderID int32, userID int32) error {

	_, err := d.database.Exec("DELETE FROM `order` WHERE id = ? AND user_id = ?", orderID, userID)
	return err
}

// GetOrdersByUserID retrieves all orders for a specific user ID.
func (d *MySqlDB) GetOrdersByUserID(userID int32) ([]*repository.Order, error) {

	rows, err := d.database.Query("SELECT id, total_price, creation_date, state FROM `order` WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*repository.Order

	// Go through each row and scan the data into the new Order
	for rows.Next() {

		var order = &repository.Order{}

		err := rows.Scan(&order.ID, &order.TotalPrice, &order.CreationDate, &order.State)
		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	return orders, nil
}

// VerifyIfOrderBelongsToUser returns true if there is a record for the given orderID and userID
func (d *MySqlDB) VerifyIfOrderBelongsToUser(orderID, userID int32) (bool, error) {
	row := d.database.QueryRow("SELECT EXISTS (SELECT 1 FROM `order` WHERE id = ? AND user_id = ?)", orderID, userID)

	var val bool
	err := row.Scan(&val)
	if err != nil {
		return false, err
	}

	return val, nil
}

// GetOrderByUserIDAndState retrieves an orders for a specific user ID and state
func (d *MySqlDB) GetOrderByUserIDAndState(userID int32, state repository.StateType) (*repository.Order, error) {

	row := d.database.QueryRow("SELECT id, total_price, creation_date FROM `order` WHERE user_id = ? AND state = ?", userID, state)

	var order = &repository.Order{}

	err := row.Scan(&order.ID, &order.TotalPrice, &order.CreationDate)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// IncrementOrderTotalPrice updates the total price of an existing order.
func (d *MySqlDB) UpdateOrderTotalPrice(orderID int32, price float64) error {

	_, err := d.database.Exec("UPDATE `order` SET total_price = ? WHERE id = ? AND state = 'CART'", price, orderID)
	return err
}

// GetOrderByOrderIdAndUserID retrieves an orders for a specific order ID and userID
func (d *MySqlDB) GetOrderByOrderIdAndUserID(orderID int32, userID int32) (*repository.Order, error) {

	row := d.database.QueryRow("SELECT total_price, creation_date, state FROM `order` WHERE id = ? AND user_id = ?", orderID, userID)

	var order = &repository.Order{}

	err := row.Scan(&order.TotalPrice, &order.CreationDate, &order.State)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// VerifyIfCartOrderExits returns true if there is a cart order for the given userID
func (d *MySqlDB) VerifyIfCartOrderExits(userID int32) (bool, error) {
	row := d.database.QueryRow("SELECT EXISTS (SELECT 1 FROM `order` WHERE state = 'CART' AND user_id = ?)", userID)

	var val bool
	err := row.Scan(&val)
	if err != nil {
		return false, err
	}

	return val, nil
}
