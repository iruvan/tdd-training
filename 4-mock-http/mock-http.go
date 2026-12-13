package mock_http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type ProductData struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	VariantName string `json:"variant_name"`
}

// ErrProductNotFound is returned when the API answers 404.
var ErrProductNotFound = errors.New("product not found")

// GetProductFromAPI fetches a product from baseURL/{productID}.
// The caller sets the timeout on client.
func GetProductFromAPI(ctx context.Context, client *http.Client, baseURL string, productID int64) (ProductData, error) {
	url := baseURL + "/" + strconv.FormatInt(productID, 10)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ProductData{}, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return ProductData{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ProductData{}, ErrProductNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return ProductData{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var result ProductData
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ProductData{}, fmt.Errorf("decode product: %w", err)
	}

	return result, nil
}
