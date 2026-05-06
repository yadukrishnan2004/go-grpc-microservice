package repository

import "database/sql"

type User struct {
	ID    string
	Name  string
	Email string
}

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) GetProfile(id string) (*User, error) {

	row := r.DB.QueryRow(
		"SELECT id, name, email FROM profiles WHERE id=$1",
		id,
	)

	var user User

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
	)

	return &user, err
}

func (r *UserRepository) UpdateProfile(
	id string,
	name string,
) error {

	_, err := r.DB.Exec(
		"UPDATE profiles SET name=$1 WHERE id=$2",
		name,
		id,
	)

	return err
}

func (r *UserRepository) DeleteProfile(id string) error {

	_, err := r.DB.Exec(
		"DELETE FROM profiles WHERE id=$1",
		id,
	)

	return err
}

func (r *UserRepository) CreateProfile(
	user *User,
) error {

	_, err := r.DB.Exec(
		"INSERT INTO profiles (id, name, email) VALUES ($1, $2, $3)",
		user.ID,
		user.Name,
		user.Email,
	)

	return err
}