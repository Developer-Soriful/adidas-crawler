package infrastructure

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	discoverydomain "github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
	productapp "github.com/Developer-Soriful/adidas-crawler/internal/product/application"
	productadidas "github.com/Developer-Soriful/adidas-crawler/internal/product/infrastructure/adidas"
	reviewapp "github.com/Developer-Soriful/adidas-crawler/internal/review/application"
	reviewdomain "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
	reviewadidas "github.com/Developer-Soriful/adidas-crawler/internal/review/infrastructure/adidas"
	sizedomain "github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
	sizeadidas "github.com/Developer-Soriful/adidas-crawler/internal/size/infrastructure/adidas"
)

type FixtureProvider struct {
	fixtureDir string
}

func NewFixtureProvider(fixtureDir string) (*FixtureProvider, error) {
	if strings.TrimSpace(fixtureDir) == "" {
		return nil, fmt.Errorf("fixture directory is required")
	}

	return &FixtureProvider{
		fixtureDir: fixtureDir,
	}, nil
}

func (p *FixtureProvider) readFixture(name string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(p.fixtureDir, name))
	if err != nil {
		return nil, fmt.Errorf("read fixture %s: %w", name, err)
	}

	return data, nil
}

// Discover returns the explicitly selected product represented by the
// available detail fixture. It does not claim that the product came from
// the listing fixture.
func (p *FixtureProvider) Discover(
	ctx context.Context,
	limit int,
) ([]discoverydomain.ProductCandidate, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if limit <= 0 {
		return nil, fmt.Errorf("product discovery limit must be greater than zero")
	}

	data, err := p.readFixture("product_detail_HB9386.json")
	if err != nil {
		return nil, err
	}

	result, err := productadidas.ParseProductDetailWithMetadata(data)
	if err != nil {
		return nil, fmt.Errorf("parse product detail fixture: %w", err)
	}

	product := result.Product

	if strings.TrimSpace(product.ProductNumber) == "" ||
		strings.TrimSpace(product.URL) == "" {
		return nil, fmt.Errorf("product detail fixture has no product number or URL")
	}

	category := strings.Join(product.Categories, " > ")

	return []discoverydomain.ProductCandidate{
		{
			ProductNumber: product.ProductNumber,
			ProductURL:    product.URL,
			Category:      category,
			DiscoveredAt:  time.Now().UTC(),
		},
	}, nil
}

func (p *FixtureProvider) FetchProductDetailWithMetadata(
	ctx context.Context,
	productURL string,
) (productapp.ProductDetailMetadata, error) {
	if err := ctx.Err(); err != nil {
		return productapp.ProductDetailMetadata{}, err
	}

	data, err := p.readFixture("product_detail_HB9386.json")
	if err != nil {
		return productapp.ProductDetailMetadata{}, err
	}

	result, err := productadidas.ParseProductDetailWithMetadata(data)
	if err != nil {
		return productapp.ProductDetailMetadata{}, fmt.Errorf(
			"parse product detail fixture: %w",
			err,
		)
	}

	if strings.TrimSpace(productURL) != "" &&
		productURL != result.Product.URL {
		return productapp.ProductDetailMetadata{}, fmt.Errorf(
			"fixture product URL mismatch: requested %s, fixture contains %s",
			productURL,
			result.Product.URL,
		)
	}

	return productapp.ProductDetailMetadata{
		Product:         result.Product,
		StatisticsURL:   result.StatisticsURL,
		FirstReviewsURL: result.FirstReviewsURL,
	}, nil
}

func (p *FixtureProvider) FetchProductStock(
	ctx context.Context,
	productNumber string,
) (sizedomain.ProductStock, error) {
	if err := ctx.Err(); err != nil {
		return sizedomain.ProductStock{}, err
	}

	if productNumber != "HB9386" {
		return sizedomain.ProductStock{}, fmt.Errorf(
			"stock fixture is unavailable for product %s",
			productNumber,
		)
	}

	data, err := p.readFixture("product_stock_HB9386.json")
	if err != nil {
		return sizedomain.ProductStock{}, err
	}

	stock, err := sizeadidas.ParseProductStock(data)
	if err != nil {
		return sizedomain.ProductStock{}, fmt.Errorf(
			"parse stock fixture: %w",
			err,
		)
	}

	return stock, nil
}

func (p *FixtureProvider) FetchReviewStatistics(
	ctx context.Context,
	statisticsURL string,
) (reviewdomain.ProductReviewSummary, error) {
	if err := ctx.Err(); err != nil {
		return reviewdomain.ProductReviewSummary{}, err
	}

	data, err := p.readFixture("product_review_statistics_HB9386.json")
	if err != nil {
		return reviewdomain.ProductReviewSummary{}, err
	}

	summary, err := reviewadidas.ParseReviewStatistics(data)
	if err != nil {
		return reviewdomain.ProductReviewSummary{}, fmt.Errorf(
			"parse review statistics fixture: %w",
			err,
		)
	}

	return summary, nil
}

func (p *FixtureProvider) FetchReviewPage(
	ctx context.Context,
	pageURL string,
) (reviewapp.ReviewPage, error) {
	if err := ctx.Err(); err != nil {
		return reviewapp.ReviewPage{}, err
	}

	data, err := p.readFixture("product_reviews_HB9386.json")
	if err != nil {
		return reviewapp.ReviewPage{}, err
	}

	page, err := reviewadidas.ParseReviews(data)
	if err != nil {
		return reviewapp.ReviewPage{}, fmt.Errorf(
			"parse reviews fixture: %w",
			err,
		)
	}

	return reviewapp.ReviewPage{
		Reviews:    page.Reviews,
		TotalPages: page.TotalPages,
		NextURL:    "",
	}, nil
}
