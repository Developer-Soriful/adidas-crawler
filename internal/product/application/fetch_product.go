package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

var (
	ErrNilProductProvider = errors.New("product provider is nil")
	ErrEmptyProductURL    = errors.New("product URL is empty")
)

type ProductDetailProvider interface {
	FetchProductDetail(
		ctx context.Context,
		url string,
	) (domain.Product, error)
}

type FetchProductUseCase struct {
	provider ProductDetailProvider
}

func NewFetchProductUseCase(
	provider ProductDetailProvider,
) (*FetchProductUseCase, error) {
	if provider == nil {
		return nil, ErrNilProductProvider
	}

	return &FetchProductUseCase{
		provider: provider,
	}, nil
}

func (useCase *FetchProductUseCase) Execute(
	ctx context.Context,
	productURL string,
) (domain.Product, error) {
	productURL = strings.TrimSpace(productURL)

	if productURL == "" {
		return domain.Product{}, ErrEmptyProductURL
	}

	if err := ctx.Err(); err != nil {
		return domain.Product{}, err
	}

	product, err := useCase.provider.FetchProductDetail(ctx, productURL)
	if err != nil {
		return domain.Product{}, fmt.Errorf(
			"fetch product detail: %w", err,
		)
	}

	return product, nil
}
