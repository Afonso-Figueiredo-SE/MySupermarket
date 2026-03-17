package repository

// Product represents the product entity in the database.
type Product struct {
	ID            int32
	Name          string
	Price         float64
	StockQuantity int32
}
