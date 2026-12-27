package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	discoveryapp "github.com/Developer-Soriful/adidas-crawler/internal/discovery/application"
	exportapp "github.com/Developer-Soriful/adidas-crawler/internal/export/application"
	productapp "github.com/Developer-Soriful/adidas-crawler/internal/product/application"
	productdomain "github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
	reviewapp "github.com/Developer-Soriful/adidas-crawler/internal/review/application"
	reviewdomain "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
	sizeapp "github.com/Developer-Soriful/adidas-crawler/internal/size/application"

	sizedomain "github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

var (
	ErrNilDiscoveryUseCase  = errors.New("discovery use case is nil")
	ErrNilProductUseCase    = errors.New("product metadata use case is nil")
	ErrNilStockUseCase      = errors.New("stock use case is nil")
	ErrNilReviewUseCase     = errors.New("product reviews use case is nil")
	ErrNilExportUseCase     = errors.New("export use case is nil")
	ErrNoProductsDiscovered = errors.New("no products discovered")
	ErrNoProductsExported   = errors.New("no products could be exported")
)

type ProductFailure struct {
	ProductNumber string
	ProductURL    string
	Stage         string
	Err           error
}

type CrawlReport struct {
	DiscoveredCount int
	ExportedCount   int
	Failures        []ProductFailure
}

type CrawlProductsUseCase struct {
	discoveryUseCase *discoveryapp.DiscoverProductsUseCase
	productUseCase   *productapp.FetchProductMetadataUseCase
	stockUseCase     *sizeapp.FetchStockUseCase
	reviewUseCase    *reviewapp.FetchProductReviewsUseCase
	exportUseCase    *exportapp.ExportProductsUseCase
}

func NewCrawlProductsUseCase(
	discoveryUseCase *discoveryapp.DiscoverProductsUseCase,
	productUseCase *productapp.FetchProductMetadataUseCase,
	stockUseCase *sizeapp.FetchStockUseCase,
	reviewUseCase *reviewapp.FetchProductReviewsUseCase,
	exportUseCase *exportapp.ExportProductsUseCase,
) (*CrawlProductsUseCase, error) {
	switch {
	case discoveryUseCase == nil:
		return nil, ErrNilDiscoveryUseCase
	case productUseCase == nil:
		return nil, ErrNilProductUseCase
	case stockUseCase == nil:
		return nil, ErrNilStockUseCase
	case reviewUseCase == nil:
		return nil, ErrNilReviewUseCase
	case exportUseCase == nil:
		return nil, ErrNilExportUseCase
	}

	return &CrawlProductsUseCase{
		discoveryUseCase: discoveryUseCase,
		productUseCase:   productUseCase,
		stockUseCase:     stockUseCase,
		reviewUseCase:    reviewUseCase,
		exportUseCase:    exportUseCase,
	}, nil
}

func (useCase *CrawlProductsUseCase) Execute(
	ctx context.Context,
	limit int,
	outputPath string,
) (CrawlReport, error) {
	var report CrawlReport

	if err := ctx.Err(); err != nil {
		return report, err
	}

	if strings.TrimSpace(outputPath) == "" {
		return report, errors.New("output path is required")
	}

	candidates, err := useCase.discoveryUseCase.Execute(ctx, limit)
	if err != nil {
		return report, fmt.Errorf("discover products: %w", err)
	}

	report.DiscoveredCount = len(candidates)

	if len(candidates) == 0 {
		return report, ErrNoProductsDiscovered
	}

	exportData := make([]exportapp.ProductExportData, 0, len(candidates))

	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return report, err
		}

		productURL := candidate.ProductURL
		productNumber := candidate.ProductNumber

		metadata, detailErr := useCase.productUseCase.Execute(ctx, productURL)

		var product productdomain.Product
		var stock sizedomain.ProductStock
		var reviewSummary reviewdomain.ProductReviewSummary
		var reviews []reviewdomain.ProductReview

		if detailErr != nil {
			if ctx.Err() != nil {
				return report, ctx.Err()
			}

			report.addFailure(productNumber, productURL, "product_detail", detailErr)

			// Fall back to the data already collected from the listing page.
			var categories []string

			if strings.TrimSpace(candidate.Category) != "" {
				categories = []string{candidate.Category}
			}

			product = productdomain.Product{
				ProductNumber: candidate.ProductNumber,
				URL:           candidate.ProductURL,
				Name:          candidate.Name,
				Categories:    categories,
				CrawledAt:     time.Now().UTC(),
			}

			if candidate.ImageURL != "" {
				product.Images = []productdomain.ProductImage{
					{
						URL: candidate.ImageURL,
						Alt: candidate.Name,
					},
				}
			}

			if candidate.Price != nil &&
				!math.IsNaN(*candidate.Price) &&
				!math.IsInf(*candidate.Price, 0) &&
				*candidate.Price >= 0 &&
				strings.TrimSpace(candidate.Currency) != "" {
				product.Price = &productdomain.Money{
					Amount:   int64(math.Round(*candidate.Price)),
					Currency: candidate.Currency,
				}
			}

			// Listing aggregate ratings are kept separate from detailed reviews.
			if candidate.Rating != nil &&
				!math.IsNaN(*candidate.Rating) &&
				!math.IsInf(*candidate.Rating, 0) &&
				candidate.ReviewCount != nil &&
				*candidate.ReviewCount >= 0 {
				reviewSummary.OverallRating = &reviewdomain.Rating{
					Value: *candidate.Rating,
					Scale: 5,
				}
				reviewSummary.ReviewCount = *candidate.ReviewCount
			}

			stock = sizedomain.ProductStock{
				ProductNumber: productNumber,
			}
		} else {
			product = metadata.Product
			productNumber = product.ProductNumber

			if strings.TrimSpace(productNumber) == "" {
				report.addFailure(
					candidate.ProductNumber,
					productURL,
					"product_detail",
					errors.New("product number is empty in product detail"),
				)
				continue
			}

			stockResult, stockErr := useCase.stockUseCase.Execute(ctx, productNumber)
			if stockErr != nil {
				if ctx.Err() != nil {
					return report, ctx.Err()
				}

				report.addFailure(productNumber, productURL, "stock", stockErr)
				stock = sizedomain.ProductStock{
					ProductNumber: productNumber,
				}
			} else {
				stock = stockResult
			}

			reviewResult, reviewErr := useCase.reviewUseCase.Execute(
				ctx,
				productNumber,
				metadata.StatisticsURL,
				metadata.FirstReviewsURL,
			)

			if reviewErr != nil {
				if ctx.Err() != nil {
					return report, ctx.Err()
				}

				report.addFailure(productNumber, productURL, "reviews", reviewErr)
			} else {
				reviewSummary = reviewResult.Summary
				reviews = reviewResult.Reviews
			}
		}

		exportData = append(exportData, exportapp.ProductExportData{
			Product:       product,
			Stock:         stock,
			SizeGuide:     sizedomain.SizeGuide{},
			ReviewSummary: reviewSummary,
			Reviews:       reviews,
		})
	}

	if err := ctx.Err(); err != nil {
		return report, err
	}

	if len(exportData) == 0 {
		return report, ErrNoProductsExported
	}

	if err := useCase.exportUseCase.Execute(ctx, exportData, outputPath); err != nil {
		return report, fmt.Errorf("export crawl results: %w", err)
	}

	report.ExportedCount = len(exportData)

	return report, nil
}

func (report *CrawlReport) addFailure(
	productNumber string,
	productURL string,
	stage string,
	err error,
) {
	report.Failures = append(report.Failures, ProductFailure{
		ProductNumber: productNumber,
		ProductURL:    productURL,
		Stage:         stage,
		Err:           err,
	})
}
