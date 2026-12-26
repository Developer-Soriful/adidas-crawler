package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

var ErrNilProductMetadataProvider = errors.New("product metadata provider is nil")

type ProductDetailMetadata struct {
	Product         domain.Product
	StatisticsURL   string
	FirstReviewsURL string
}

type ProductDetailMetadataProvider interface {
	FetchProductDetailWithMetadata(
		ctx context.Context,
		url string,
	) (ProductDetailMetadata, error)
}

type FetchProductMetadataUseCase struct {
	provider ProductDetailMetadataProvider
}

func NewFetchProductMetadataUseCase(
	provider ProductDetailMetadataProvider,
) (*FetchProductMetadataUseCase, error) {
	if provider == nil {
		return nil, ErrNilProductMetadataProvider
	}

	return &FetchProductMetadataUseCase{
		provider: provider,
	}, nil
}

func (useCase *FetchProductMetadataUseCase) Execute(
	ctx context.Context,
	productURL string,
) (ProductDetailMetadata, error) {
	productURL = strings.TrimSpace(productURL)

	if productURL == "" {
		return ProductDetailMetadata{}, ErrEmptyProductURL
	}

	if err := ctx.Err(); err != nil {
		return ProductDetailMetadata{}, err
	}

	result, err := useCase.provider.FetchProductDetailWithMetadata(
		ctx,
		productURL,
	)
	if err != nil {
		return ProductDetailMetadata{}, fmt.Errorf(
			"fetch product detail metadata: %w",
			err,
		)
	}

	return result, nil
}
