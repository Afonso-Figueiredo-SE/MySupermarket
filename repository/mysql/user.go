package mysql

import (
	"supermarket/repository"
)

// CreateUser adds a new user to the database
func (d *MySqlDB) CreateUser(user *repository.User) error {

	_, err := d.database.Exec("INSERT INTO user (email, password) VALUES (?, ?)", user.Email, user.Password)
	return err
}

// UpdateUserPassword updates an existing user's password in the database
func (d *MySqlDB) UpdateUserPassword(userID int32, newPassword string) error {

	_, err := d.database.Exec("UPDATE user SET password = ? WHERE id = ?", newPassword, userID)
	return err
}

// DeleteUser removes a user from the database
func (d *MySqlDB) DeleteUser(userID int32) error {

	_, err := d.database.Exec("DELETE FROM user WHERE id = ?", userID)
	return err
}

// GetUserByEmail retrieve a user by email
func (d *MySqlDB) GetUserByEmail(email string) (*repository.User, error) {

	row := d.database.QueryRow("SELECT id, password, role FROM user WHERE email = ?", email)

	var user repository.User
	err := row.Scan(&user.ID, &user.Password, &user.Role)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
