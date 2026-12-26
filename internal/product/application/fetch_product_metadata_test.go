package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

type metadataTestProvider struct {
	result ProductDetailMetadata
	err    error
	called bool
}

func (provider *metadataTestProvider) FetchProductDetailWithMetadata(
	ctx context.Context,
	productURL string,
) (ProductDetailMetadata, error) {
	provider.called = true

	if provider.err != nil {
		return ProductDetailMetadata{}, provider.err
	}

	return provider.result, nil
}

func TestNewFetchProductMetadataUseCaseRejectsNilProvider(t *testing.T) {
	uc, err := NewFetchProductMetadataUseCase(nil)

	if !errors.Is(err, ErrNilProductMetadataProvider) {
		t.Fatalf("expected ErrNilProductMetadataProvider, got %v", err)
	}

	if uc != nil {
		t.Fatal("expected nil use case")
	}
}

func TestFetchProductMetadataUseCaseReturnsMetadata(t *testing.T) {
	expected := ProductDetailMetadata{
		Product: domain.Product{
			ProductNumber: "HB9386",
			Name:          "Test Product",
		},
		StatisticsURL:   "https://www.adidas.jp/gw/prd/reviews/HB9386/statistics/14245",
		FirstReviewsURL: "https://www.adidas.jp/gw/prd/reviews/HB9386",
	}

	provider := &metadataTestProvider{
		result: expected,
	}

	uc, err := NewFetchProductMetadataUseCase(provider)
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	result, err := uc.Execute(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)
	if err != nil {
		t.Fatalf("unexpected execution error: %v", err)
	}

	if !provider.called {
		t.Fatal("expected provider to be called")
	}

	if result.Product.ProductNumber != expected.Product.ProductNumber {
		t.Errorf(
			"expected product number %q, got %q",
			expected.Product.ProductNumber,
			result.Product.ProductNumber,
		)
	}

	if result.StatisticsURL != expected.StatisticsURL {
		t.Errorf(
			"expected statistics URL %q, got %q",
			expected.StatisticsURL,
			result.StatisticsURL,
		)
	}

	if result.FirstReviewsURL != expected.FirstReviewsURL {
		t.Errorf(
			"expected reviews URL %q, got %q",
			expected.FirstReviewsURL,
			result.FirstReviewsURL,
		)
	}
}

func TestFetchProductMetadataUseCaseRejectsEmptyURL(t *testing.T) {
	provider := &metadataTestProvider{}

	uc, err := NewFetchProductMetadataUseCase(provider)
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	_, err = uc.Execute(context.Background(), "   ")

	if !errors.Is(err, ErrEmptyProductURL) {
		t.Fatalf("expected ErrEmptyProductURL, got %v", err)
	}

	if provider.called {
		t.Fatal("provider should not be called for an empty URL")
	}
}

func TestFetchProductMetadataUseCaseReturnsProviderError(t *testing.T) {
	expectedErr := errors.New("metadata provider failed")

	provider := &metadataTestProvider{
		err: expectedErr,
	}

	uc, err := NewFetchProductMetadataUseCase(provider)
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	_, err = uc.Execute(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped provider error, got %v", err)
	}
}

func TestFetchProductMetadataUseCaseRespectsContextCancellation(t *testing.T) {
	provider := &metadataTestProvider{}

	uc, err := NewFetchProductMetadataUseCase(provider)
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = uc.Execute(
		ctx,
		"https://www.adidas.jp/products/HB9386/",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if provider.called {
		t.Fatal("provider should not be called after context cancellation")
	}
}
