package mock_db

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tokopedia/tdk/go/sql/sqldb"
	"gopkg.in/DATA-DOG/go-sqlmock.v1"
)

func TestGetProductFromDB(t *testing.T) {
	ctx := context.Background()
	productID := int64(123)
	expectedQuery := regexp.QuoteMeta(queryGetProduct)

	tests := []struct {
		name    string
		mock    func(m sqlmock.Sqlmock)
		want    ProductData
		wantErr bool
	}{
		{
			name: "success",
			mock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnRows(sqlmock.NewRows([]string{"product_id", "product_name", "variant_name"}).
						AddRow(productID, "product name", "variant name"))
			},
			want: ProductData{
				ProductID:   productID,
				ProductName: "product name",
				VariantName: "variant name",
			},
			wantErr: false,
		},
		{
			name: "failed",
			mock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnError(errors.New("err"))
			},
			want:    ProductData{},
			wantErr: true,
		},
		{
			name: "no rows",
			mock: func(m sqlmock.Sqlmock) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnRows(sqlmock.NewRows([]string{"product_id", "product_name", "variant_name"}))
			},
			want:    ProductData{},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)

			tt.mock(mock)

			got, err := GetProductFromDB(sqldb.NewFromDB(db, db, "postgres"),
				ctx, productID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProductFromDB() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetProductFromDB() got = %v, want %v", got, tt.want)
			}
		})
	}
}
