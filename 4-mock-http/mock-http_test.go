package mock_http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetProductFromAPI(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		want    ProductData
		wantErr bool
		errIs   error
	}{
		{
			name:   "success",
			status: http.StatusOK,
			body:   `{"product_id":123,"product_name":"product name","variant_name":"variant name"}`,
			want:   ProductData{ProductID: 123, ProductName: "product name", VariantName: "variant name"},
		},
		{name: "not found", status: http.StatusNotFound, wantErr: true, errIs: ErrProductNotFound},
		{name: "server error", status: http.StatusInternalServerError, body: `{}`, wantErr: true},
		{name: "invalid body", status: http.StatusOK, body: `not json`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/123" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			got, err := GetProductFromAPI(context.Background(), srv.Client(), srv.URL, 123)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetProductFromAPI() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.errIs != nil && !errors.Is(err, tt.errIs) {
				t.Errorf("GetProductFromAPI() error = %v, want %v", err, tt.errIs)
			}
			if got != tt.want {
				t.Errorf("GetProductFromAPI() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetProductFromAPI_Unreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	if _, err := GetProductFromAPI(context.Background(), srv.Client(), srv.URL, 123); err == nil {
		t.Fatal("expected an error from a closed server")
	}
}
