package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

var (
	ErrInvalidMaxPages   = errors.New("maximum review pages must be greater than zero")
	ErrNilReviewProvider = errors.New("review page provider is nil")
	ErrPaginationLoop    = errors.New("review pagination loop detected")
)

// REVIEW PAGE REPRESENTS ONE PAGE OF REVIEWS.
type ReviewPage struct {
	Reviews    []domain.ProductReview
	TotalPages int
	NextURL    string
}

// REVIEW PAGE PROVIDER FETCHES REVIEW PAGES FROM A SOURCE.
type ReviewPageProvider interface {
	FetchReviewPage(ctx context.Context, url string) (ReviewPage, error)
}

// FETCH REVIEWS USE CASE COLLECTS REVIEWS FROM PAGINATED RESPONSES.
type FetchReviewsUseCase struct {
	provider ReviewPageProvider
	maxPages int
}

// NEW FETCH REVIEWS USE CASE CREATES A REVIEW FETCHING WORKFLOW.
func NewFetchReviewsUseCase(
	provider ReviewPageProvider,
	maxPages int,
) (*FetchReviewsUseCase, error) {
	if provider == nil {
		return nil, ErrNilReviewProvider
	}

	if maxPages <= 0 {
		return nil, ErrInvalidMaxPages
	}

	return &FetchReviewsUseCase{
		provider: provider,
		maxPages: maxPages,
	}, nil
}

// EXECUTE FETCHES REVIEW PAGES BY FOLLOWING THE API NEXT URL.
func (useCase *FetchReviewsUseCase) Execute(
	ctx context.Context,
	firstPageURL string,
) ([]domain.ProductReview, error) {
	if firstPageURL == "" {
		return nil, errors.New("first review page URL is empty")
	}

	var allReviews []domain.ProductReview

	visitedURLs := make(map[string]struct{})
	seenReviewIDs := make(map[string]struct{})

	nextURL := firstPageURL

	for pageNumber := 0; pageNumber < useCase.maxPages && nextURL != ""; pageNumber++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if _, exists := visitedURLs[nextURL]; exists {
			return nil, fmt.Errorf(
				"%w: %s",
				ErrPaginationLoop,
				nextURL,
			)
		}

		visitedURLs[nextURL] = struct{}{}

		page, err := useCase.provider.FetchReviewPage(ctx, nextURL)
		if err != nil {
			return nil, fmt.Errorf(
				"fetch review page %d: %w",
				pageNumber+1,
				err,
			)
		}

		for _, review := range page.Reviews {
			if review.ReviewID == "" {
				continue
			}

			if _, exists := seenReviewIDs[review.ReviewID]; exists {
				continue
			}

			seenReviewIDs[review.ReviewID] = struct{}{}
			allReviews = append(allReviews, review)
		}

		nextURL = page.NextURL
	}

	return allReviews, nil
}
