package application

import (
	"context"
	"errors"
	"testing"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

type mockReviewPageProvider struct {
	pages      map[string]ReviewPage
	calls      []string
	fetchError error
}

func (mock *mockReviewPageProvider) FetchReviewPage(
	ctx context.Context,
	url string,
) (ReviewPage, error) {
	mock.calls = append(mock.calls, url)

	if err := ctx.Err(); err != nil {
		return ReviewPage{}, err
	}

	if mock.fetchError != nil {
		return ReviewPage{}, mock.fetchError
	}

	page, exists := mock.pages[url]
	if !exists {
		return ReviewPage{}, errors.New("page not found")
	}

	return page, nil
}

func TestFetchReviewsPagination(t *testing.T) {
	provider := &mockReviewPageProvider{
		pages: map[string]ReviewPage{
			"page-1": {
				Reviews: []domain.ProductReview{
					{ReviewID: "review-1"},
				},
				NextURL: "page-2",
			},
			"page-2": {
				Reviews: []domain.ProductReview{
					{ReviewID: "review-2"},
				},
			},
		},
	}

	useCase, err := NewFetchReviewsUseCase(provider, 10)
	if err != nil {
		t.Fatal(err)
	}

	reviews, err := useCase.Execute(context.Background(), "page-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(reviews) != 2 {
		t.Fatalf("expected 2 reviews, got %d", len(reviews))
	}

	if reviews[0].ReviewID != "review-1" ||
		reviews[1].ReviewID != "review-2" {
		t.Errorf("unexpected review order: %+v", reviews)
	}

	if len(provider.calls) != 2 {
		t.Errorf("expected 2 page requests, got %d", len(provider.calls))
	}
}

func TestFetchReviewsRespectsMaxPages(t *testing.T) {
	provider := &mockReviewPageProvider{
		pages: map[string]ReviewPage{
			"page-1": {
				Reviews: []domain.ProductReview{{ReviewID: "review-1"}},
				NextURL: "page-2",
			},
			"page-2": {
				Reviews: []domain.ProductReview{{ReviewID: "review-2"}},
				NextURL: "page-3",
			},
		},
	}

	useCase, err := NewFetchReviewsUseCase(provider, 1)
	if err != nil {
		t.Fatal(err)
	}

	reviews, err := useCase.Execute(context.Background(), "page-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(reviews) != 1 {
		t.Errorf("expected 1 review, got %d", len(reviews))
	}

	if len(provider.calls) != 1 {
		t.Errorf("expected 1 request, got %d", len(provider.calls))
	}
}

func TestFetchReviewsReturnsProviderError(t *testing.T) {
	expectedErr := errors.New("upstream request failed")

	provider := &mockReviewPageProvider{
		fetchError: expectedErr,
	}

	useCase, err := NewFetchReviewsUseCase(provider, 5)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(context.Background(), "page-1")

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected provider error, got %v", err)
	}
}

func TestFetchReviewsRespectsContextCancellation(t *testing.T) {
	provider := &mockReviewPageProvider{}

	useCase, err := NewFetchReviewsUseCase(provider, 5)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = useCase.Execute(ctx, "page-1")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}

	if len(provider.calls) != 0 {
		t.Errorf("expected no requests, got %d", len(provider.calls))
	}
}

func TestNewFetchReviewsUseCaseValidation(t *testing.T) {
	if _, err := NewFetchReviewsUseCase(nil, 5); err != ErrNilReviewProvider {
		t.Errorf("expected ErrNilReviewProvider, got %v", err)
	}

	provider := &mockReviewPageProvider{}

	if _, err := NewFetchReviewsUseCase(provider, 0); err != ErrInvalidMaxPages {
		t.Errorf("expected ErrInvalidMaxPages, got %v", err)
	}
}

func TestFetchReviewsRemovesDuplicateReviewIDs(t *testing.T) {
	provider := &mockReviewPageProvider{
		pages: map[string]ReviewPage{
			"page-1": {
				Reviews: []domain.ProductReview{
					{ReviewID: "review-1"},
					{ReviewID: "review-2"},
				},
				NextURL: "page-2",
			},
			"page-2": {
				Reviews: []domain.ProductReview{
					{ReviewID: "review-2"},
					{ReviewID: "review-3"},
				},
			},
		},
	}

	useCase, err := NewFetchReviewsUseCase(provider, 5)
	if err != nil {
		t.Fatal(err)
	}

	reviews, err := useCase.Execute(context.Background(), "page-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(reviews) != 3 {
		t.Fatalf("expected 3 unique reviews, got %d", len(reviews))
	}
}

func TestFetchReviewsDetectsPaginationLoop(t *testing.T) {
	provider := &mockReviewPageProvider{
		pages: map[string]ReviewPage{
			"page-1": {
				Reviews: []domain.ProductReview{
					{ReviewID: "review-1"},
				},
				NextURL: "page-2",
			},
			"page-2": {
				Reviews: []domain.ProductReview{
					{ReviewID: "review-2"},
				},
				NextURL: "page-1",
			},
		},
	}

	useCase, err := NewFetchReviewsUseCase(provider, 5)
	if err != nil {
		t.Fatal(err)
	}

	_, err = useCase.Execute(context.Background(), "page-1")

	if !errors.Is(err, ErrPaginationLoop) {
		t.Fatalf("expected ErrPaginationLoop, got %v", err)
	}

	if len(provider.calls) != 2 {
		t.Errorf("expected 2 requests before detecting loop, got %d", len(provider.calls))
	}
}
