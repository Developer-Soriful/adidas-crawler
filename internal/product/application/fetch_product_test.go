package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

var errProviderFailed = errors.New("provider failed")

type fakeProductDetailProvider struct {
	product domain.Product
	err     error
	called  bool
	url     string
}

func (fake *fakeProductDetailProvider) FetchProductDetail(
	ctx context.Context,
	url string,
) (domain.Product, error) {
	fake.called = true
	fake.url = url
	return fake.product, fake.err
}

func TestNewFetchProductUseCaseRejectsNilProvider(t *testing.T) {
	_, err := NewFetchProductUseCase(nil)

	if !errors.Is(err, ErrNilProductProvider) {
		t.Fatalf("expected ErrNilProductProvider, got %v", err)
	}
}

func TestFetchProductRejectsEmptyURL(t *testing.T) {
	provider := &fakeProductDetailProvider{}
	useCase, err := NewFetchProductUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(context.Background(), "  ")

	if !errors.Is(err, ErrEmptyProductURL) {
		t.Fatalf("expected ErrEmptyProductURL, got %v", err)
	}

	if provider.called {
		t.Fatal("provider should not be called for an empty URL")
	}
}

func TestFetchProductReturnsProduct(t *testing.T) {
	expected := domain.Product{
		ProductNumber: "HB9386",
		Name:          "Test Product",
	}

	provider := &fakeProductDetailProvider{
		product: expected,
	}

	useCase, err := NewFetchProductUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	got, err := useCase.Execute(
		context.Background(),
		" https://www.adidas.jp/products/HB9386/ ",
	)
	if err != nil {
		t.Fatal(err)
	}

	if got.ProductNumber != expected.ProductNumber {
		t.Fatalf("expected product number %q, got %q",
			expected.ProductNumber, got.ProductNumber)
	}

	if provider.url != "https://www.adidas.jp/products/HB9386/" {
		t.Fatalf("unexpected provider URL: %q", provider.url)
	}
}

func TestFetchProductReturnsProviderError(t *testing.T) {
	provider := &fakeProductDetailProvider{
		err: errProviderFailed,
	}

	useCase, err := NewFetchProductUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(
		context.Background(),
		"https://www.adidas.jp/products/HB9386/",
	)

	if !errors.Is(err, errProviderFailed) {
		t.Fatalf("expected wrapped provider error, got %v", err)
	}
}

func TestFetchProductRespectsContextCancellation(t *testing.T) {
	provider := &fakeProductDetailProvider{}
	useCase, err := NewFetchProductUseCase(provider)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = useCase.Execute(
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
