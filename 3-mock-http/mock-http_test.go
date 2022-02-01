package mock_http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/jarcoal/httpmock"
)

func TestGetProductFromAPI(t *testing.T) {
	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	ctx := context.Background()
	productID := int64(123)
	url := productURL + "123"

	tests := []struct {
		name    string
		mock    func()
		want    ProductData
		wantErr bool
	}{
		{
			name: "success",
			mock: func() {
				bytes, _ := json.Marshal(ProductData{
					ProductID:   123,
					ProductName: "product name",
					VariantName: "variant name",
				})
				httpmock.RegisterResponder(http.MethodGet, url,
					httpmock.NewBytesResponder(http.StatusOK, bytes))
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
			mock: func() {
				httpmock.RegisterNoResponder(
					httpmock.NewErrorResponder(errors.New("err")))
			},
			want:    ProductData{},
			wantErr: true,
		},
		{
			name: "not found",
			mock: func() {
				httpmock.RegisterResponder(http.MethodGet, url,
					httpmock.NewBytesResponder(http.StatusNotFound, nil))
			},
			want:    ProductData{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpmock.Activate()
			defer httpmock.DeactivateAndReset()
			tt.mock()

			got, err := GetProductFromAPI(ctx, productID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProductFromAPI() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetProductFromAPI() got = %v, want %v", got, tt.want)
			}
		})
	}
}
