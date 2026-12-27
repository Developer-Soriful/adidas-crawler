package infrastructure

import (
	"fmt"

	bootstrapapp "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/application"
	discoveryapp "github.com/Developer-Soriful/adidas-crawler/internal/discovery/application"
	exportapp "github.com/Developer-Soriful/adidas-crawler/internal/export/application"
	excelexport "github.com/Developer-Soriful/adidas-crawler/internal/export/infrastructure/excel"
	productapp "github.com/Developer-Soriful/adidas-crawler/internal/product/application"
	reviewapp "github.com/Developer-Soriful/adidas-crawler/internal/review/application"
	sizeapp "github.com/Developer-Soriful/adidas-crawler/internal/size/application"
)

func NewFixtureContainer(
	maxReviewPages int,
	fixtureDir string,
) (*Container, error) {
	provider, err := NewFixtureProvider(fixtureDir)
	if err != nil {
		return nil, fmt.Errorf("create fixture provider: %w", err)
	}

	discoveryUseCase := discoveryapp.NewFixtureDiscoverProductsUseCase(provider)

	productUseCase, err := productapp.NewFetchProductMetadataUseCase(provider)
	if err != nil {
		return nil, fmt.Errorf("create product metadata use case: %w", err)
	}

	stockUseCase, err := sizeapp.NewFetchStockUseCase(provider)
	if err != nil {
		return nil, fmt.Errorf("create stock use case: %w", err)
	}

	reviewsUseCase, err := reviewapp.NewFetchReviewsUseCase(
		provider,
		maxReviewPages,
	)
	if err != nil {
		return nil, fmt.Errorf("create reviews use case: %w", err)
	}

	statisticsUseCase, err := reviewapp.NewFetchStatisticsUseCase(provider)
	if err != nil {
		return nil, fmt.Errorf("create statistics use case: %w", err)
	}

	productReviewsUseCase, err := reviewapp.NewFetchProductReviewsUseCase(
		reviewsUseCase,
		statisticsUseCase,
	)
	if err != nil {
		return nil, fmt.Errorf("create product reviews use case: %w", err)
	}

	excelExporter := excelexport.NewExcelExporter()

	exportUseCase, err := exportapp.NewExportProductsUseCase(excelExporter)
	if err != nil {
		return nil, fmt.Errorf("create export use case: %w", err)
	}

	crawlUseCase, err := bootstrapapp.NewCrawlProductsUseCase(
		discoveryUseCase,
		productUseCase,
		stockUseCase,
		productReviewsUseCase,
		exportUseCase,
	)
	if err != nil {
		return nil, fmt.Errorf("create crawl products use case: %w", err)
	}

	return &Container{
		CrawlProducts: crawlUseCase,
	}, nil
}
