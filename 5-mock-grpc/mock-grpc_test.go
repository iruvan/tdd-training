package mock_grpc

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/iruvan/tdd-training/5-mock-grpc/pb"
	"go.uber.org/mock/gomock"
)

func Test_repo_GetProductFromGRPC(t *testing.T) {
	ctx := context.Background()
	productID := int64(1234)

	tests := []struct {
		name    string
		mock    func(m *MockProductServiceClient)
		want    ProductData
		wantErr bool
	}{
		{
			name: "success",
			mock: func(m *MockProductServiceClient) {
				m.EXPECT().GetProduct(ctx, gomock.Cond(isRequestFor(productID))).
					Return(&pb.GetProductResponse{
						Product: &pb.Product{
							ProductId:   productID,
							Name:        "product name",
							VariantName: "variant name",
						},
					}, nil)
			},
			want: ProductData{
				ProductID:   productID,
				ProductName: "product name",
				VariantName: "variant name",
			},
			wantErr: false,
		},
		{
			name: "empty data",
			mock: func(m *MockProductServiceClient) {
				m.EXPECT().GetProduct(ctx, gomock.Cond(isRequestFor(productID))).
					Return(nil, nil)
			},
			want:    ProductData{},
			wantErr: false,
		},
		{
			name: "failed get grpc",
			mock: func(m *MockProductServiceClient) {
				m.EXPECT().GetProduct(ctx, gomock.Cond(isRequestFor(productID))).
					Return(nil, errors.New("err"))
			},
			want:    ProductData{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctl := gomock.NewController(t)
			defer ctl.Finish()
			mockProduct := NewMockProductServiceClient(ctl)
			r := &repo{
				product: mockProduct,
			}

			tt.mock(mockProduct)
			got, err := r.GetProductFromGRPC(ctx, productID)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProductFromGRPC() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetProductFromGRPC() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func isRequestFor(productID int64) func(*pb.GetProductRequest) bool {
	return func(req *pb.GetProductRequest) bool { return req.GetProductId() == productID }
}
