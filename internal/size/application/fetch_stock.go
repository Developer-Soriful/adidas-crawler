package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

var (
	ErrNilStockProvider   = errors.New("stock provider is nil")
	ErrEmptyProductNumber = errors.New("product number is empty")
)

type ProductStockProvider interface {
	FetchProductStock(
		ctx context.Context,
		productNumber string,
	) (domain.ProductStock, error)
}

type FetchStockUseCase struct {
	provider ProductStockProvider
}

func NewFetchStockUseCase(
	provider ProductStockProvider,
) (*FetchStockUseCase, error) {
	if provider == nil {
		return nil, ErrNilStockProvider
	}

	return &FetchStockUseCase{provider: provider}, nil
}

func (useCase *FetchStockUseCase) Execute(
	ctx context.Context,
	productNumber string,
) (domain.ProductStock, error) {
	productNumber = strings.TrimSpace(productNumber)

	if productNumber == "" {
		return domain.ProductStock{}, ErrEmptyProductNumber
	}

	if err := ctx.Err(); err != nil {
		return domain.ProductStock{}, err
	}

	stock, err := useCase.provider.FetchProductStock(ctx, productNumber)
	if err != nil {
		return domain.ProductStock{}, fmt.Errorf(
			"fetch product stock: %w", err,
		)
	}

	return stock, nil
}
