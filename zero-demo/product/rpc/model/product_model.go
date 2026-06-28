package model

import (
	"context"
	"database/sql"
	"time"
)

// Product 商品表模型
type Product struct {
	Id        int64     `db:"id"`
	Name      string    `db:"name"`
	Price     float64   `db:"price"`
	Stock     int64     `db:"stock"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// ProductModel 商品模型接口
type ProductModel interface {
	FindOne(ctx context.Context, id int64) (*Product, error)
	Insert(ctx context.Context, data *Product) (sql.Result, error)
	Update(ctx context.Context, data *Product) error
	Delete(ctx context.Context, id int64) error
}