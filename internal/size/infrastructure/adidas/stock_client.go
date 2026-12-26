package adidas

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

const (
	adidasBaseURL        = "https://www.adidas.jp"
	stockPathPrefix      = "/gw/stc/inline/products/"
	maxStockResponseSize = 2 << 20 // 2 MB
)

type StockClient struct {
	httpClient *http.Client
}

func NewStockClient(client *http.Client) (*StockClient, error) {
	if client == nil {
		return nil, fmt.Errorf("HTTP client is nil")
	}

	return &StockClient{
		httpClient: client,
	}, nil
}

func (client *StockClient) FetchProductStock(
	ctx context.Context,
	productNumber string,
) (domain.ProductStock, error) {
	productNumber = strings.TrimSpace(productNumber)

	if productNumber == "" {
		return domain.ProductStock{}, fmt.Errorf("product number is empty")
	}

	endpoint := adidasBaseURL + stockPathPrefix +
		url.PathEscape(productNumber) + "/stock"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return domain.ProductStock{}, fmt.Errorf(
			"create stock request: %w", err,
		)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return domain.ProductStock{}, fmt.Errorf(
			"request product stock: %w", err,
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.ProductStock{}, fmt.Errorf(
			"stock API returned HTTP status %d", resp.StatusCode,
		)
	}

	body, err := io.ReadAll(
		io.LimitReader(resp.Body, maxStockResponseSize+1),
	)
	if err != nil {
		return domain.ProductStock{}, fmt.Errorf(
			"read stock response: %w", err,
		)
	}

	if len(body) > maxStockResponseSize {
		return domain.ProductStock{}, fmt.Errorf(
			"stock response exceeds %d bytes",
			maxStockResponseSize,
		)
	}

	stock, err := ParseProductStock(body)
	if err != nil {
		return domain.ProductStock{}, fmt.Errorf(
			"parse product stock: %w", err,
		)
	}

	if stock.ProductNumber != productNumber {
		return domain.ProductStock{}, fmt.Errorf(
			"stock response product mismatch: requested %q, received %q",
			productNumber,
			stock.ProductNumber,
		)
	}

	return stock, nil
}
