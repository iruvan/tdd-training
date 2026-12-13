package mock_grpc

import (
	"context"

	"github.com/iruvan/tdd-training/5-mock-grpc/pb"
)

//go:generate protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative pb/product.proto
//go:generate go tool mockgen -destination=mock_grpc_mock_test.go -package=mock_grpc github.com/iruvan/tdd-training/5-mock-grpc/pb ProductServiceClient

type ProductData struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	VariantName string `json:"variant_name"`
}

type repo struct {
	product pb.ProductServiceClient
}

func (r *repo) GetProductFromGRPC(ctx context.Context, productID int64) (ProductData, error) {
	result, err := r.product.GetProduct(ctx, &pb.GetProductRequest{ProductId: productID})
	if err != nil {
		return ProductData{}, err
	}

	// Getters are nil-safe, so a missing product yields an empty ProductData.
	product := result.GetProduct()
	return ProductData{
		ProductID:   product.GetProductId(),
		ProductName: product.GetName(),
		VariantName: product.GetVariantName(),
	}, nil
}
