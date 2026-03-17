package repository

type DatabaseDriver interface {

	// Database related operations
	Close() error

	// Schema related operations
	IsInitialized() (bool, error)
	GetSchemaVersion() (int32, error)
	ApplyMigration(stm string) error
	UpdateSchemaVersion(version int32) error

	// External operations that can be performed on item data.
	CreateItem(item *Item) error
	UpdateItem(orderID, productID int32, item *Item) error
	DeleteItem(orderID, productID int32) error
	GetItemsByOrderID(orderID int32) ([]*Item, error)
	GetItemsByOrderIDAndProductID(orderID, productID int32) (*Item, error)

	// External operations that can be performed on order data.
	CreateOrder(order *Order) error
	UpdateOrderStateByIDAndUserID(orderID int32, userID int32, state StateType) error
	DeleteOrderByIDAndUserID(orderID int32, userID int32) error
	GetOrdersByUserID(userID int32) ([]*Order, error)
	VerifyIfOrderBelongsToUser(orderID, userID int32) (bool, error)
	GetOrderByUserIDAndState(userID int32, state StateType) (*Order, error)
	UpdateOrderTotalPrice(orderID int32, price float64) error
	GetOrderByOrderIdAndUserID(orderID int32, userID int32) (*Order, error)
	VerifyIfCartOrderExits(userID int32) (bool, error)

	// External operations that can be performed on product data.
	CreateProduct(product *Product) error
	UpdateProduct(productID int32, product *Product) error
	DeleteProduct(productID int32) error
	GetProducts() ([]*Product, error)
	GetProductByID(productID int32) (*Product, error)

	// External operations that can be performed on user data.
	CreateUser(user *User) error
	UpdateUserPassword(userID int32, newPassword string) error
	DeleteUser(userID int32) error
	GetUserByEmail(email string) (*User, error)
}
