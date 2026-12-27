package infrastructure

import (
	"fmt"

	bootstrapapp "github.com/Developer-Soriful/adidas-crawler/internal/bootstrap/application"
	discoveryapp "github.com/Developer-Soriful/adidas-crawler/internal/discovery/application"
	discoveryadidas "github.com/Developer-Soriful/adidas-crawler/internal/discovery/infrastructure/adidas"
	exportapp "github.com/Developer-Soriful/adidas-crawler/internal/export/application"
	excelexport "github.com/Developer-Soriful/adidas-crawler/internal/export/infrastructure/excel"
	"github.com/Developer-Soriful/adidas-crawler/internal/platform/httpclient"
	productapp "github.com/Developer-Soriful/adidas-crawler/internal/product/application"
	productadidas "github.com/Developer-Soriful/adidas-crawler/internal/product/infrastructure/adidas"
	reviewapp "github.com/Developer-Soriful/adidas-crawler/internal/review/application"
	reviewadidas "github.com/Developer-Soriful/adidas-crawler/internal/review/infrastructure/adidas"
	sizeapp "github.com/Developer-Soriful/adidas-crawler/internal/size/application"
	sizeadidas "github.com/Developer-Soriful/adidas-crawler/internal/size/infrastructure/adidas"
)

type Container struct {
	CrawlProducts *bootstrapapp.CrawlProductsUseCase
}

func NewContainer(
	maxReviewPages int,
	listingURLs ...string,
) (*Container, error) {
	httpClient := httpclient.NewClient(httpclient.DefaultConfig())

	// Product discovery
	listingClient, err := discoveryadidas.NewListingClient(httpClient)
	if err != nil {
		return nil, fmt.Errorf("create listing client: %w", err)
	}

	discoveryProvider, err := discoveryadidas.NewProductDiscoveryProvider(
		listingClient,
		listingURLs...,
	)
	if err != nil {
		return nil, fmt.Errorf("create product discovery provider: %w", err)
	}

	discoveryUseCase := discoveryapp.NewDiscoverProductsUseCase(discoveryProvider)

	// Product details
	detailClient, err := productadidas.NewDetailClient(httpClient)
	if err != nil {
		return nil, fmt.Errorf("create product detail client: %w", err)
	}

	productUseCase, err := productapp.NewFetchProductMetadataUseCase(detailClient)
	if err != nil {
		return nil, fmt.Errorf("create product metadata use case: %w", err)
	}

	// Product stock
	stockClient, err := sizeadidas.NewStockClient(httpClient)
	if err != nil {
		return nil, fmt.Errorf("create stock client: %w", err)
	}

	stockUseCase, err := sizeapp.NewFetchStockUseCase(stockClient)
	if err != nil {
		return nil, fmt.Errorf("create stock use case: %w", err)
	}

	// Product reviews
	reviewClient, err := reviewadidas.NewReviewClient(httpClient)
	if err != nil {
		return nil, fmt.Errorf("create review client: %w", err)
	}

	statisticsClient, err := reviewadidas.NewStatisticsClient(httpClient)
	if err != nil {
		return nil, fmt.Errorf("create statistics client: %w", err)
	}

	reviewsUseCase, err := reviewapp.NewFetchReviewsUseCase(
		reviewClient,
		maxReviewPages,
	)
	if err != nil {
		return nil, fmt.Errorf("create reviews use case: %w", err)
	}

	statisticsUseCase, err := reviewapp.NewFetchStatisticsUseCase(statisticsClient)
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

	// Excel export
	excelExporter := excelexport.NewExcelExporter()

	exportUseCase, err := exportapp.NewExportProductsUseCase(excelExporter)
	if err != nil {
		return nil, fmt.Errorf("create export use case: %w", err)
	}

	// Crawl orchestration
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
