package repository

import "database/sql"

type User struct {
	ID       string
	Email    string
	Password string
}

type AuthRepository struct {
	DB *sql.DB
}

func (r *AuthRepository) CreateUser(user *User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users (id, email, password) VALUES ($1, $2, $3)",
		user.ID,
		user.Email,
		user.Password,
	)

	return err
}

func (r *AuthRepository) GetUserByEmail(email string) (*User, error) {
	row := r.DB.QueryRow(
		"SELECT id, email, password FROM users WHERE email=$1",
		email,
	)

	var user User

	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Password,
	)

	return &user, err
}