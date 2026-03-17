package repository

type StateType string

const (
	StateCart StateType = "CART"
	StatePaid StateType = "PAID"
)

// Order represents the order entity in the database.
type Order struct {
	ID           int32
	UserID       int32
	TotalPrice   float64
	CreationDate string
	State        StateType
}
