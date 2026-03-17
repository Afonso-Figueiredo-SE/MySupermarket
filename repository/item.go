package repository

// Item represents the item entity in the database.
type Item struct {
	OrderID   int32
	ProductID int32
	Quantity  int32
	Price     float64
}
