package mock_grpc

import (
	"context"
	"errors"
	"github.com/golang/mock/gomock"
	pb "github.com/tokopedia/grpc/tome/proto"
	"reflect"
	"testing"
)

func Test_repo_GetProductFromGRPC(t *testing.T) {
	ctx := context.Background()
	productID := int64(1234)

	tests := []struct {
		name    string
		mock    func(m *MockproductClient)
		want    ProductData
		wantErr bool
	}{
		{
			name: "success",
			mock: func(m *MockproductClient) {
				m.EXPECT().ProductInfoReq(ctx, productID).
					Return(&pb.ProductInfoResponse{
						Data: []*pb.ProductInfoResponseData{{
							Basic: &pb.Basic{
								ProductID: productID,
								Name:      "product name",
							},
						}},
					}, nil)
			},
			want: ProductData{
				ProductID:   productID,
				ProductName: "product name",
			},
			wantErr: false,
		},
		{
			name: "empty data",
			mock: func(m *MockproductClient) {
				m.EXPECT().ProductInfoReq(ctx, productID).
					Return(nil, nil)
			},
			want:    ProductData{},
			wantErr: false,
		},
		{
			name: "failed get grpc",
			mock: func(m *MockproductClient) {
				m.EXPECT().ProductInfoReq(ctx, productID).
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
			mockProduct := NewMockproductClient(ctl)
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
