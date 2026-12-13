package mock_db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type ProductData struct {
	ProductID   int64  `db:"product_id"`
	ProductName string `db:"product_name"`
	VariantName string `db:"variant_name"`
}

const queryGetProduct = `
	SELECT 
		product_id, product_name, variant_name 
	FROM 
		t_product 
	WHERE 
		product_id = $1
`

// Querier is the part of pgx used here. *pgx.Conn and *pgxpool.Pool satisfy it.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// GetProductFromDB returns the product, or an empty ProductData if there is no such row.
func GetProductFromDB(ctx context.Context, db Querier, productID int64) (ProductData, error) {
	rows, err := db.Query(ctx, queryGetProduct, productID)
	if err != nil {
		return ProductData{}, err
	}

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[ProductData])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProductData{}, nil
		}

		return ProductData{}, err
	}

	return result, nil
}
