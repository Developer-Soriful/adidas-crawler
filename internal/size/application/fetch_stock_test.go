package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

var errStockProviderFailed = errors.New("stock provider failed")

type fakeProductStockProvider struct {
	stock  domain.ProductStock
	err    error
	called bool
	number string
}

func (fake *fakeProductStockProvider) FetchProductStock(
	ctx context.Context,
	productNumber string,
) (domain.ProductStock, error) {
	fake.called = true
	fake.number = productNumber
	return fake.stock, fake.err
}

func TestNewFetchStockUseCaseRejectsNilProvider(t *testing.T) {
	_, err := NewFetchStockUseCase(nil)

	if !errors.Is(err, ErrNilStockProvider) {
		t.Fatalf("expected ErrNilStockProvider, got %v", err)
	}
}

func TestFetchStockRejectsEmptyProductNumber(t *testing.T) {
	provider := &fakeProductStockProvider{}
	useCase, err := NewFetchStockUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(context.Background(), "  ")

	if !errors.Is(err, ErrEmptyProductNumber) {
		t.Fatalf("expected ErrEmptyProductNumber, got %v", err)
	}

	if provider.called {
		t.Fatal("provider should not be called for an empty product number")
	}
}

func TestFetchStockReturnsStock(t *testing.T) {
	expected := domain.ProductStock{
		ProductNumber: "HB9386",
		Status:        "OUT_OF_STOCK",
		Variants: []domain.SizeVariant{
			{
				SKU:         "HB9386_760",
				Label:       "XS",
				Available:   false,
				StockStatus: "OUT_OF_STOCK",
				Quantity:    0,
			},
		},
	}

	provider := &fakeProductStockProvider{stock: expected}

	useCase, err := NewFetchStockUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	got, err := useCase.Execute(context.Background(), " HB9386 ")
	if err != nil {
		t.Fatal(err)
	}

	if got.ProductNumber != expected.ProductNumber {
		t.Fatalf("expected product number %q, got %q",
			expected.ProductNumber, got.ProductNumber)
	}

	if provider.number != "HB9386" {
		t.Fatalf("expected trimmed product number HB9386, got %q",
			provider.number)
	}

	if len(got.Variants) != 1 || got.Variants[0].Label != "XS" {
		t.Fatalf("unexpected stock variants: %+v", got.Variants)
	}
}

func TestFetchStockReturnsProviderError(t *testing.T) {
	provider := &fakeProductStockProvider{
		err: errStockProviderFailed,
	}

	useCase, err := NewFetchStockUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(context.Background(), "HB9386")

	if !errors.Is(err, errStockProviderFailed) {
		t.Fatalf("expected wrapped provider error, got %v", err)
	}
}

func TestFetchStockRespectsContextCancellation(t *testing.T) {
	provider := &fakeProductStockProvider{}

	useCase, err := NewFetchStockUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = useCase.Execute(ctx, "HB9386")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if provider.called {
		t.Fatal("provider should not be called after context cancellation")
	}
}
