package adidas

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/application"
	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

const (
	productDetailBaseURL = "https://www.adidas.jp/gw/prd/details/"
	maxProductDetailSize = 5 << 20 // 5 MB
)

type DetailClient struct {
	httpClient *http.Client
}

func NewDetailClient(client *http.Client) (*DetailClient, error) {
	if client == nil {
		return nil, fmt.Errorf("HTTP client is nil")
	}

	return &DetailClient{
		httpClient: client,
	}, nil
}

func (client *DetailClient) FetchProductDetail(
	ctx context.Context,
	productURL string,
) (domain.Product, error) {
	result, err := client.FetchProductDetailWithMetadata(ctx, productURL)
	if err != nil {
		return domain.Product{}, err
	}

	return result.Product, nil
}

func (client *DetailClient) FetchProductDetailWithMetadata(
	ctx context.Context,
	productURL string,
) (application.ProductDetailMetadata, error) {
	productNumber, err := extractProductNumber(productURL)
	if err != nil {
		return application.ProductDetailMetadata{}, err
	}

	endpoint := productDetailBaseURL + productNumber + "/detail"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"create product detail request: %w", err,
		)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"request product detail: %w", err,
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"product detail API returned HTTP status %d",
			resp.StatusCode,
		)
	}

	body, err := io.ReadAll(
		io.LimitReader(resp.Body, maxProductDetailSize+1),
	)
	if err != nil {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"read product detail response: %w", err,
		)
	}

	if len(body) > maxProductDetailSize {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"product detail response exceeds %d bytes",
			maxProductDetailSize,
		)
	}

	result, err := ParseProductDetailWithMetadata(body)
	if err != nil {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"parse product detail: %w", err,
		)
	}

	if result.Product.ProductNumber != productNumber {
		return application.ProductDetailMetadata{}, fmt.Errorf(
			"product detail mismatch: requested %q, received %q",
			productNumber,
			result.Product.ProductNumber,
		)
	}

	return application.ProductDetailMetadata{
		Product:         result.Product,
		StatisticsURL:   result.StatisticsURL,
		FirstReviewsURL: result.FirstReviewsURL,
	}, nil
}

func extractProductNumber(rawURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", fmt.Errorf("invalid product URL: %w", err)
	}

	if parsed.Scheme != "https" ||
		parsed.Host != "www.adidas.jp" ||
		parsed.User != nil ||
		parsed.RawQuery != "" ||
		parsed.Fragment != "" {
		return "", fmt.Errorf("invalid Adidas product URL")
	}

	productPath := strings.Trim(parsed.Path, "/")
	if productPath == "" {
		return "", fmt.Errorf("invalid Adidas product path")
	}

	segments := strings.Split(productPath, "/")
	var productNumber string

	// PDF example format: /products/HB9386/
	if len(segments) == 2 && segments[0] == "products" {
		productNumber = segments[1]
	} else {
		// Actual listing format: /product-slug/JQ5838.html
		if len(segments) != 2 {
			return "", fmt.Errorf("invalid Adidas product path")
		}

		lastSegment := segments[len(segments)-1]
		if !strings.HasSuffix(lastSegment, ".html") {
			return "", fmt.Errorf("invalid Adidas product path")
		}

		productNumber = strings.TrimSuffix(lastSegment, ".html")
	}

	if productNumber == "" {
		return "", fmt.Errorf("invalid product number in URL")
	}

	for _, r := range productNumber {
		if !((r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '-') {
			return "", fmt.Errorf("invalid product number in URL")
		}
	}

	return productNumber, nil
}
