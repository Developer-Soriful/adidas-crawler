package application

import "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"

type ReviewResult struct {
	ProductNumber string
	Summary       domain.ProductReviewSummary
	Reviews       []domain.ProductReview
}
