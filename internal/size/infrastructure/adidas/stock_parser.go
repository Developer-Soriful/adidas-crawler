package adidas

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

var (
	ErrEmptyStockResponse = errors.New("stock response is empty")
	ErrMissingProductID   = errors.New("stock response is missing product_id")
)

type stockResponse struct {
	ProductID string `json:"product_id"`
	Status    string `json:"status"`
	Stock     []struct {
		SKU       string `json:"sku"`
		Variation string `json:"variation"`
		Status    string `json:"status"`
		Quantity  int    `json:"quantity"`
	} `json:"stock"`
}

func ParseProductStock(data []byte) (domain.ProductStock, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return domain.ProductStock{}, ErrEmptyStockResponse
	}

	var response stockResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return domain.ProductStock{}, fmt.Errorf(
			"decode stock response: %w",
			err,
		)
	}

	productID := strings.TrimSpace(response.ProductID)
	if productID == "" {
		return domain.ProductStock{}, ErrMissingProductID
	}

	result := domain.ProductStock{
		ProductNumber: productID,
		Status:        strings.TrimSpace(response.Status),
		Variants:      make([]domain.SizeVariant, 0, len(response.Stock)),
	}

	for _, item := range response.Stock {
		status := strings.TrimSpace(item.Status)

		variant := domain.SizeVariant{
			SKU:         strings.TrimSpace(item.SKU),
			Label:       strings.TrimSpace(item.Variation),
			Available:   item.Quantity > 0 && status != "OUT_OF_STOCK",
			StockStatus: status,
			Quantity:    item.Quantity,
		}

		result.Variants = append(result.Variants, variant)
	}

	return result, nil
}
