package repository

type RoleType string

const (
	UserRole          RoleType = "CUSTOMER"
	AdministratorRole RoleType = "ADMIN"
)

// User represents the user entity in the database.
type User struct {
	ID       int32
	Email    string
	Password string
	Role     RoleType
}
