package application

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	discoveryapp "github.com/Developer-Soriful/adidas-crawler/internal/discovery/application"
	discoverydomain "github.com/Developer-Soriful/adidas-crawler/internal/discovery/domain"
	exportapp "github.com/Developer-Soriful/adidas-crawler/internal/export/application"
	productapp "github.com/Developer-Soriful/adidas-crawler/internal/product/application"
	productdomain "github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
	reviewapp "github.com/Developer-Soriful/adidas-crawler/internal/review/application"
	reviewdomain "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
	sizeapp "github.com/Developer-Soriful/adidas-crawler/internal/size/application"
	sizedomain "github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

// Fake discovery provider.

type crawlCandidateProvider struct {
	candidates []discoverydomain.ProductCandidate
	err        error
}

func (provider *crawlCandidateProvider) Discover(
	ctx context.Context,
	limit int,
) ([]discoverydomain.ProductCandidate, error) {
	if provider.err != nil {
		return nil, provider.err
	}

	if len(provider.candidates) > limit {
		return provider.candidates[:limit], nil
	}

	return provider.candidates, nil
}

// Fake product metadata provider.

type crawlMetadataProvider struct {
	result productapp.ProductDetailMetadata
	err    error
	calls  int
	cancel context.CancelFunc
}

func (provider *crawlMetadataProvider) FetchProductDetailWithMetadata(
	ctx context.Context,
	productURL string,
) (productapp.ProductDetailMetadata, error) {
	provider.calls++

	if provider.cancel != nil {
		provider.cancel()
	}

	if provider.err != nil {
		return productapp.ProductDetailMetadata{}, provider.err
	}

	return provider.result, nil
}

// Fake stock provider.

type crawlStockProvider struct {
	stock sizedomain.ProductStock
	err   error
	calls int
}

func (provider *crawlStockProvider) FetchProductStock(
	ctx context.Context,
	productNumber string,
) (sizedomain.ProductStock, error) {
	provider.calls++

	if provider.err != nil {
		return sizedomain.ProductStock{}, provider.err
	}

	return provider.stock, nil
}

// Fake review providers.

type crawlReviewPageProvider struct {
	err   error
	calls int
}

func (provider *crawlReviewPageProvider) FetchReviewPage(
	ctx context.Context,
	url string,
) (reviewapp.ReviewPage, error) {
	provider.calls++

	if provider.err != nil {
		return reviewapp.ReviewPage{}, provider.err
	}

	return reviewapp.ReviewPage{}, nil
}

type crawlStatisticsProvider struct {
	summary reviewdomain.ProductReviewSummary
	err     error
	calls   int
}

func (provider *crawlStatisticsProvider) FetchReviewStatistics(
	ctx context.Context,
	url string,
) (reviewdomain.ProductReviewSummary, error) {
	provider.calls++

	if provider.err != nil {
		return reviewdomain.ProductReviewSummary{}, provider.err
	}

	return provider.summary, nil
}

// Fake exporter.

type crawlExporter struct {
	data   []exportapp.ProductExportData
	output string
	err    error
	calls  int
}

func (exporter *crawlExporter) Export(
	ctx context.Context,
	data []exportapp.ProductExportData,
	outputPath string,
) error {
	exporter.calls++

	if exporter.err != nil {
		return exporter.err
	}

	exporter.data = append([]exportapp.ProductExportData(nil), data...)
	exporter.output = outputPath

	return nil
}

// Test fixture.

type crawlTestDependencies struct {
	useCase            *CrawlProductsUseCase
	metadataProvider   *crawlMetadataProvider
	stockProvider      *crawlStockProvider
	reviewPageProvider *crawlReviewPageProvider
	statsProvider      *crawlStatisticsProvider
	exporter           *crawlExporter
}

func newCrawlTestDependencies(
	t *testing.T,
	candidates []discoverydomain.ProductCandidate,
) *crawlTestDependencies {
	t.Helper()

	discoveryProvider := &crawlCandidateProvider{
		candidates: candidates,
	}

	discoveryUseCase := discoveryapp.NewDiscoverProductsUseCase(
		discoveryProvider,
	)

	metadataProvider := &crawlMetadataProvider{
		result: productapp.ProductDetailMetadata{
			Product: productdomain.Product{
				ProductNumber: "HB9386",
				URL:           "https://www.adidas.jp/products/HB9386/",
				Name:          "Test Product",
			},
			StatisticsURL:   "https://www.adidas.jp/gw/prd/reviews/HB9386/statistics/14245",
			FirstReviewsURL: "https://www.adidas.jp/gw/prd/reviews/HB9386",
		},
	}

	productUseCase, err := productapp.NewFetchProductMetadataUseCase(
		metadataProvider,
	)
	if err != nil {
		t.Fatalf("create product metadata use case: %v", err)
	}

	stockProvider := &crawlStockProvider{
		stock: sizedomain.ProductStock{
			ProductNumber: "HB9386",
			Status:        "OUT_OF_STOCK",
		},
	}

	stockUseCase, err := sizeapp.NewFetchStockUseCase(stockProvider)
	if err != nil {
		t.Fatalf("create stock use case: %v", err)
	}

	reviewPageProvider := &crawlReviewPageProvider{}
	reviewsUseCase, err := reviewapp.NewFetchReviewsUseCase(
		reviewPageProvider,
		2,
	)
	if err != nil {
		t.Fatalf("create reviews use case: %v", err)
	}

	statsProvider := &crawlStatisticsProvider{
		summary: reviewdomain.ProductReviewSummary{
			ReviewCount: 10,
		},
	}

	statisticsUseCase, err := reviewapp.NewFetchStatisticsUseCase(
		statsProvider,
	)
	if err != nil {
		t.Fatalf("create statistics use case: %v", err)
	}

	productReviewsUseCase, err := reviewapp.NewFetchProductReviewsUseCase(
		reviewsUseCase,
		statisticsUseCase,
	)
	if err != nil {
		t.Fatalf("create product reviews use case: %v", err)
	}

	exporter := &crawlExporter{}
	exportUseCase, err := exportapp.NewExportProductsUseCase(exporter)
	if err != nil {
		t.Fatalf("create export use case: %v", err)
	}

	crawlUseCase, err := NewCrawlProductsUseCase(
		discoveryUseCase,
		productUseCase,
		stockUseCase,
		productReviewsUseCase,
		exportUseCase,
	)
	if err != nil {
		t.Fatalf("create crawl use case: %v", err)
	}

	return &crawlTestDependencies{
		useCase:            crawlUseCase,
		metadataProvider:   metadataProvider,
		stockProvider:      stockProvider,
		reviewPageProvider: reviewPageProvider,
		statsProvider:      statsProvider,
		exporter:           exporter,
	}
}

func oneCrawlCandidate() []discoverydomain.ProductCandidate {
	return []discoverydomain.ProductCandidate{
		{
			ProductNumber: "HB9386",
			ProductURL:    "https://www.adidas.jp/products/HB9386/",
		},
	}
}

// Tests.

func TestNewCrawlProductsUseCaseRejectsNilDependencies(t *testing.T) {
	_, err := NewCrawlProductsUseCase(nil, nil, nil, nil, nil)
	if !errors.Is(err, ErrNilDiscoveryUseCase) {
		t.Fatalf("expected ErrNilDiscoveryUseCase, got %v", err)
	}
}

func TestCrawlProductsExportsSuccessfulProduct(t *testing.T) {
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())
	outputPath := filepath.Join(t.TempDir(), "products.xlsx")

	report, err := deps.useCase.Execute(
		context.Background(),
		1,
		outputPath,
	)
	if err != nil {
		t.Fatalf("unexpected crawl error: %v", err)
	}

	if report.DiscoveredCount != 1 {
		t.Errorf("expected 1 discovered product, got %d", report.DiscoveredCount)
	}

	if report.ExportedCount != 1 {
		t.Errorf("expected 1 exported product, got %d", report.ExportedCount)
	}

	if len(report.Failures) != 0 {
		t.Errorf("expected no failures, got %d", len(report.Failures))
	}

	if deps.exporter.calls != 1 {
		t.Errorf("expected exporter to be called once, got %d", deps.exporter.calls)
	}

	if len(deps.exporter.data) != 1 {
		t.Fatalf("expected 1 exported data item, got %d", len(deps.exporter.data))
	}

	if deps.exporter.data[0].Product.ProductNumber != "HB9386" {
		t.Errorf(
			"expected product HB9386, got %q",
			deps.exporter.data[0].Product.ProductNumber,
		)
	}

	if deps.exporter.output != outputPath {
		t.Errorf("expected output path %q, got %q", outputPath, deps.exporter.output)
	}
}

func TestCrawlProductsSkipsProductWhenDetailFails(t *testing.T) {
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())
	deps.metadataProvider.err = errors.New("detail API failed")

	report, err := deps.useCase.Execute(
		context.Background(),
		1,
		filepath.Join(t.TempDir(), "products.xlsx"),
	)

	if !errors.Is(err, ErrNoProductsExported) {
		t.Fatalf("expected ErrNoProductsExported, got %v", err)
	}

	detailFailure := reportFailure(report, "product_detail")
	if !errors.Is(detailFailure, deps.metadataProvider.err) {
		t.Fatal("expected product detail failure to be recorded")
	}

	if report.ExportedCount != 0 {
		t.Errorf("expected 0 exported products, got %d", report.ExportedCount)
	}

	if deps.exporter.calls != 0 {
		t.Errorf("exporter should not be called, got %d calls", deps.exporter.calls)
	}
}
func TestCrawlProductsExportsProductWhenStockFails(t *testing.T) {
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())
	deps.stockProvider.err = errors.New("stock API failed")

	report, err := deps.useCase.Execute(
		context.Background(),
		1,
		filepath.Join(t.TempDir(), "products.xlsx"),
	)
	if err != nil {
		t.Fatalf("unexpected crawl error: %v", err)
	}

	if report.ExportedCount != 1 {
		t.Errorf("expected 1 exported product, got %d", report.ExportedCount)
	}

	if len(report.Failures) != 1 || report.Failures[0].Stage != "stock" {
		t.Errorf("expected one stock failure, got %+v", report.Failures)
	}

	if len(deps.exporter.data) != 1 {
		t.Fatalf("expected one exported item, got %d", len(deps.exporter.data))
	}

	if deps.exporter.data[0].Stock.ProductNumber != "HB9386" {
		t.Errorf(
			"expected fallback stock product number HB9386, got %q",
			deps.exporter.data[0].Stock.ProductNumber,
		)
	}
}

func TestCrawlProductsExportsProductWhenReviewsFail(t *testing.T) {
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())
	deps.statsProvider.err = errors.New("statistics API failed")

	report, err := deps.useCase.Execute(
		context.Background(),
		1,
		filepath.Join(t.TempDir(), "products.xlsx"),
	)
	if err != nil {
		t.Fatalf("unexpected crawl error: %v", err)
	}

	if report.ExportedCount != 1 {
		t.Errorf("expected 1 exported product, got %d", report.ExportedCount)
	}

	if len(report.Failures) != 1 || report.Failures[0].Stage != "reviews" {
		t.Errorf("expected one reviews failure, got %+v", report.Failures)
	}
}

func TestCrawlProductsReturnsErrorWhenNoProductsDiscovered(t *testing.T) {
	deps := newCrawlTestDependencies(t, nil)

	report, err := deps.useCase.Execute(
		context.Background(),
		1,
		filepath.Join(t.TempDir(), "products.xlsx"),
	)

	if !errors.Is(err, ErrNoProductsDiscovered) {
		t.Fatalf("expected ErrNoProductsDiscovered, got %v", err)
	}

	if report.DiscoveredCount != 0 {
		t.Errorf("expected 0 discovered products, got %d", report.DiscoveredCount)
	}

	if deps.exporter.calls != 0 {
		t.Errorf("exporter should not be called, got %d calls", deps.exporter.calls)
	}
}

func TestCrawlProductsReturnsErrorWhenAllProductDetailsFail(t *testing.T) {
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())
	deps.metadataProvider.err = errors.New("detail API failed")

	report, err := deps.useCase.Execute(
		context.Background(),
		1,
		filepath.Join(t.TempDir(), "products.xlsx"),
	)

	if !errors.Is(err, ErrNoProductsExported) {
		t.Fatalf("expected ErrNoProductsExported, got %v", err)
	}

	if report.ExportedCount != 0 {
		t.Errorf("expected 0 exported products, got %d", report.ExportedCount)
	}
}

func TestCrawlProductsRejectsEmptyOutputPath(t *testing.T) {
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())

	_, err := deps.useCase.Execute(context.Background(), 1, "  ")
	if err == nil {
		t.Fatal("expected error for empty output path")
	}

	if deps.metadataProvider.calls != 0 {
		t.Errorf("discovery pipeline should not run, got %d metadata calls", deps.metadataProvider.calls)
	}
}

func TestCrawlProductsRespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	deps := newCrawlTestDependencies(t, oneCrawlCandidate())
	deps.metadataProvider.cancel = cancel

	_, err := deps.useCase.Execute(
		ctx,
		1,
		filepath.Join(t.TempDir(), "products.xlsx"),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if deps.exporter.calls != 0 {
		t.Errorf("exporter should not be called, got %d calls", deps.exporter.calls)
	}
}

func reportFailure(report CrawlReport, stage string) error {
	for _, failure := range report.Failures {
		if failure.Stage == stage {
			return failure.Err
		}
	}

	return nil
}
