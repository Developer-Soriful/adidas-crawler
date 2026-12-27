package infrastructure

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	discoverydomain "github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
	discoveryadidas "github.com/Developer-Soriful/adidas-crawler/internal/discovery/infrastructure/adidas"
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

// Discover returns unique product candidates parsed from local listing HTML
// fixtures. It does not perform live website crawling.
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

	entries, err := os.ReadDir(p.fixtureDir)
	if err != nil {
		return nil, fmt.Errorf("read fixture directory: %w", err)
	}

	type listingFixture struct {
		pageNumber int
		filePath   string
	}

	fixtures := make([]listingFixture, 0)

	const prefix = "men_sneakers_page"
	const suffix = ".html"

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if !strings.HasPrefix(name, prefix) ||
			!strings.HasSuffix(name, suffix) {
			continue
		}

		pageNumberText := strings.TrimSuffix(
			strings.TrimPrefix(name, prefix),
			suffix,
		)

		pageNumber, err := strconv.Atoi(pageNumberText)
		if err != nil || pageNumber <= 0 {
			continue
		}

		fixtures = append(fixtures, listingFixture{
			pageNumber: pageNumber,
			filePath:   filepath.Join(p.fixtureDir, name),
		})
	}

	if len(fixtures) == 0 {
		return nil, fmt.Errorf("no listing HTML fixtures found in %s", p.fixtureDir)
	}

	sort.Slice(fixtures, func(i, j int) bool {
		return fixtures[i].pageNumber < fixtures[j].pageNumber
	})

	candidates := make([]discoverydomain.ProductCandidate, 0, limit)
	seenProducts := make(map[string]struct{}, limit)

	for _, fixture := range fixtures {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		data, err := os.ReadFile(fixture.filePath)
		if err != nil {
			return nil, fmt.Errorf(
				"read listing fixture page %d: %w",
				fixture.pageNumber,
				err,
			)
		}

		page, err := discoveryadidas.ParseFixtureListingPage(
			bytes.NewReader(data),
			"https://www.adidas.jp",
		)
		if err != nil {
			return nil, fmt.Errorf(
				"parse listing fixture page %d: %w",
				fixture.pageNumber,
				err,
			)
		}

		discoveredAt := time.Now().UTC()

		for _, product := range page.Products {
			if err := ctx.Err(); err != nil {
				return nil, err
			}

			productNumber := strings.TrimSpace(product.ProductNumber)
			productURL := strings.TrimSpace(product.ProductURL)

			if productNumber == "" || productURL == "" {
				continue
			}

			if _, exists := seenProducts[productNumber]; exists {
				continue
			}

			seenProducts[productNumber] = struct{}{}

			candidates = append(candidates, discoverydomain.ProductCandidate{
				ProductNumber: productNumber,
				ProductURL:    productURL,
				Category:      page.Category,
				Name:          product.Name,
				ImageURL:      product.ImageURL,
				Price:         product.Price,
				Currency:      product.Currency,
				Rating:        product.Rating,
				ReviewCount:   product.ReviewCount,
				DiscoveredAt:  discoveredAt,
			})

			if len(candidates) >= limit {
				return candidates, nil
			}
		}
	}

	return candidates, nil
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
	requestedURL := strings.TrimSpace(productURL)
	fixtureURL := strings.TrimSpace(result.Product.URL)

	if requestedURL == "" {
		return productapp.ProductDetailMetadata{}, fmt.Errorf(
			"product URL is required to read detail fixture",
		)
	}

	if requestedURL != fixtureURL {
		return productapp.ProductDetailMetadata{}, fmt.Errorf(
			"fixture product URL mismatch: requested %s, fixture contains %s",
			requestedURL,
			fixtureURL,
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
	expectedURL := "https://www.adidas.jp/gw/prd/reviews/HB9386/statistics/14245"

	if strings.TrimSpace(statisticsURL) != expectedURL {
		return reviewdomain.ProductReviewSummary{}, fmt.Errorf(
			"review statistics fixture URL mismatch: requested %s, fixture supports %s",
			statisticsURL,
			expectedURL,
		)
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
	expectedURL := "https://www.adidas.jp/gw/prd/reviews/HB9386"

	if strings.TrimSpace(pageURL) != expectedURL {
		return reviewapp.ReviewPage{}, fmt.Errorf(
			"review page fixture URL mismatch: requested %s, fixture supports %s",
			pageURL,
			expectedURL,
		)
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
