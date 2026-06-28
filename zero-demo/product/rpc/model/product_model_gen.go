package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

const (
	productName = "products"
)

type defaultProductModel struct {
	conn  sqlx.SqlConn
	table string
}

func NewProductModel(conn sqlx.SqlConn) ProductModel {
	return &defaultProductModel{
		conn:  conn,
		table: productName,
	}
}

func (m *defaultProductModel) FindOne(ctx context.Context, id int64) (*Product, error) {
	query := fmt.Sprintf("select `id`, `name`, `price`, `stock`, `created_at`, `updated_at` from %s where `id` = ? limit 1", m.table)
	var resp Product
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	switch err {
	case nil:
		return &resp, nil
	case sqlx.ErrNotFound:
		return nil, nil
	default:
		return nil, err
	}
}

func (m *defaultProductModel) Insert(ctx context.Context, data *Product) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (`name`, `price`, `stock`, `created_at`, `updated_at`) values (?, ?, ?, ?, ?)", m.table)
	ret, err := m.conn.ExecCtx(ctx, query, data.Name, data.Price, data.Stock, data.CreatedAt, data.UpdatedAt)
	return ret, err
}

func (m *defaultProductModel) Update(ctx context.Context, data *Product) error {
	query := fmt.Sprintf("update %s set `name` = ?, `price` = ?, `stock` = ?, `updated_at` = ? where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, data.Name, data.Price, data.Stock, data.UpdatedAt, data.Id)
	return err
}

func (m *defaultProductModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("delete from %s where `id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

func (m *defaultProductModel) tableName() string {
	if m.table == "" {
		return productName
	}
	return m.table
}