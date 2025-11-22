package repository

import (
	"database/sql"
	"errors"
	"product-api/internal/domain"
)

// Interface CRUD Product
type ProductRepository interface {
	Create(product domain.Product) (domain.Product, error)
	FindAll() ([]domain.Product, error)
	FindByID(id int) (domain.Product, error)
	Update(product domain.Product) error
	Delete(id int) error
}

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) Create(product domain.Product) (domain.Product, error) {
	query := `
		INSERT INTO products (name, price, description)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(query, product.Name, product.Price, product.Description).
		Scan(&product.ID, &product.CreatedAt)

	if err != nil {
		return product, err
	}

	return product, nil
}

func (r *productRepository) FindAll() ([]domain.Product, error) {
	query := `
		SELECT id, name, price, description, created_at
		FROM products
		ORDER BY id DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var products []domain.Product

	for rows.Next() {
		var p domain.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil
}

func (r *productRepository) FindByID(id int) (domain.Product, error) {
	var p domain.Product

	query := `
		SELECT id, name, price, description, created_at
		FROM products
		WHERE id = $1
	`

	err := r.db.QueryRow(query, id).
		Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.CreatedAt)

	if err == sql.ErrNoRows {
		return p, errors.New("product not found")
	}

	return p, err
}

func (r *productRepository) Update(product domain.Product) error {
	query := `
		UPDATE products SET name=$1, price=$2, description=$3
		WHERE id=$4
	`

	_, err := r.db.Exec(query, product.Name, product.Price, product.Description, product.ID)
	return err
}

func (r *productRepository) Delete(id int) error {
	query := `DELETE FROM products WHERE id=$1`

	_, err := r.db.Exec(query, id)
	return err
}
