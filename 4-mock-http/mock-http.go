package mock_http

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/tokopedia/tdk/go/net/httpclient"
)

type ProductData struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	VariantName string `json:"variant_name"`
}

const productURL = "product-url.com/"

func GetProductFromAPI(ctx context.Context, productID int64) (ProductData, error) {
	httpCli := httpclient.NewSimple(2 * time.Second)
	url := productURL + strconv.FormatInt(productID, 10)
	header := http.Header{}
	header.Add("Cache-Control", "no-cache")
	header.Add("Content-Type", "application/json")

	var result ProductData
	httpResp, err := httpCli.GetDecode(ctx, url, header, &result)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			return ProductData{}, errors.New("product not found")
		}

		return ProductData{}, err
	}

	return result, nil
}
