package repository

import (
	"database/sql"
	"errors"
	"product-api/internal/domain"
)

type UserRepository interface {
	Create(user domain.User) (domain.User, error)
	FindByEmail(email string) (domain.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db}
}

// Create : menyimpan user baru ke database
func (r *userRepository) Create(user domain.User) (domain.User, error) {
	query := `
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(query, user.Name, user.Email, user.Password).
		Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		return user, err
	}

	return user, nil
}

// FindByEmail : mencari user berdasarkan email
func (r *userRepository) FindByEmail(email string) (domain.User, error) {
	var user domain.User

	query := `
		SELECT id, name, email, password, created_at
		FROM users
		WHERE email = $1
	`

	err := r.db.QueryRow(query, email).
		Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return user, errors.New("user not found")
	}

	if err != nil {
		return user, err
	}

	return user, nil
}
