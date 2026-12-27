package adidas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

var (
	ErrEmptyStatisticsResponse = errors.New("review statistics response is empty")
)

type adidasStatisticsResponse struct {
	NotRecommendedCount  *int    `json:"not_recommended_count"`
	RecommendedCount     *int    `json:"recommended_count"`
	AverageOverallRating float64 `json:"average_overall_rating"`
	TotalReviewCount     int     `json:"total_review_count"`
	OverallRatingRange   float64 `json:"overall_rating_range"`

	RatingsAverages []adidasRatingAverage `json:"ratings_averages"`
}

type adidasRatingAverage struct {
	ID            string  `json:"id"`
	ValueRange    float64 `json:"value_range"`
	AverageRating float64 `json:"average_rating"`
	Label         string  `json:"label"`
}

func ParseReviewStatistics(data []byte) (domain.ProductReviewSummary, error) {
	if len(data) == 0 {
		return domain.ProductReviewSummary{}, ErrEmptyStatisticsResponse
	}

	// REMOVE UTF-8 BOM BEFORE JSON DECODING.
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	var response adidasStatisticsResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return domain.ProductReviewSummary{}, fmt.Errorf(
			"decode Adidas review statistics: %w",
			err,
		)
	}

	if response.OverallRatingRange <= 0 && response.TotalReviewCount > 0 {
		return domain.ProductReviewSummary{}, errors.New(
			"invalid overall rating range",
		)
	}

	var overallRating *domain.Rating

	if response.TotalReviewCount > 0 {
		overallRating = &domain.Rating{
			Value: response.AverageOverallRating,
			Scale: response.OverallRatingRange,
		}
	}

	var recommendedRate *float64

	if response.TotalReviewCount > 0 && response.RecommendedCount != nil {
		rate := float64(*response.RecommendedCount) /
			float64(response.TotalReviewCount) * 100

		recommendedRate = &rate
	}

	dimensions := make([]domain.RatingDimension, 0, len(response.RatingsAverages))

	for _, average := range response.RatingsAverages {
		dimensions = append(dimensions, domain.RatingDimension{
			ID:   average.ID,
			Name: average.Label,
			Rating: domain.Rating{
				Value: average.AverageRating,
				Scale: average.ValueRange,
			},
		})
	}

	return domain.ProductReviewSummary{
		OverallRating:       overallRating,
		ReviewCount:         response.TotalReviewCount,
		RecommendedRate:     recommendedRate,
		RecommendedCount:    response.RecommendedCount,
		NotRecommendedCount: response.NotRecommendedCount,
		Dimensions:          dimensions,
	}, nil
}
