package mock_grpc

import (
	"context"
	pb "github.com/tokopedia/grpc/tome/proto"
)

type ProductData struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	VariantName string `json:"variant_name"`
}

type repo struct {
	product productClient
}

//go:generate mockgen -source=mock-grpc.go -package=mock_grpc -destination=mock_grpc_mock_test.go
type productClient interface {
	ProductInfoReq(ctx context.Context, productID int64) (res *pb.ProductInfoResponse, err error)
}

func (r *repo) GetProductFromGRPC(ctx context.Context, productID int64) (ProductData, error) {
	result, err := r.product.ProductInfoReq(ctx, productID)
	if err != nil {
		return ProductData{}, err
	}
	if result == nil || len(result.Data) == 0 || result.Data[0] == nil {
		return ProductData{}, nil
	}

	product := result.Data[0].Basic
	return ProductData{
		ProductID:   product.GetProductID(),
		ProductName: product.GetName(),
	}, nil
}
