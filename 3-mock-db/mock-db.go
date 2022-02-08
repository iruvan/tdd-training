package mock_db

import (
	"context"
	"database/sql"

	"github.com/tokopedia/tdk/go/sql/sqldb"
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

func GetProductFromDB(db *sqldb.DB, ctx context.Context, productID int64) (ProductData, error) {
	var result ProductData
	err := db.GetContext(ctx, &result, queryGetProduct, productID)
	if err != nil {
		if err == sql.ErrNoRows {
			return ProductData{}, nil
		}

		return ProductData{}, err
	}

	return result, nil
}
