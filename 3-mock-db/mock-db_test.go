package mock_db

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestGetProductFromDB(t *testing.T) {
	ctx := context.Background()
	productID := int64(123)
	expectedQuery := regexp.QuoteMeta(queryGetProduct)

	tests := []struct {
		name    string
		mock    func(m pgxmock.PgxConnIface)
		want    ProductData
		wantErr bool
	}{
		{
			name: "success",
			mock: func(m pgxmock.PgxConnIface) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnRows(pgxmock.NewRows([]string{"product_id", "product_name", "variant_name"}).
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
			mock: func(m pgxmock.PgxConnIface) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnError(errors.New("err"))
			},
			want:    ProductData{},
			wantErr: true,
		},
		{
			name: "no rows",
			mock: func(m pgxmock.PgxConnIface) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnRows(pgxmock.NewRows([]string{"product_id", "product_name", "variant_name"}))
			},
			want:    ProductData{},
			wantErr: false,
		},
		{
			name: "row error",
			mock: func(m pgxmock.PgxConnIface) {
				m.ExpectQuery(expectedQuery).WithArgs(productID).
					WillReturnRows(pgxmock.NewRows([]string{"product_id", "product_name", "variant_name"}).
						AddRow(productID, "product name", "variant name").
						RowError(0, errors.New("err")))
			},
			want:    ProductData{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock, err := pgxmock.NewConn()
			require.NoError(t, err)

			tt.mock(mock)

			got, err := GetProductFromDB(ctx, mock, productID)
			require.NoError(t, mock.ExpectationsWereMet())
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
