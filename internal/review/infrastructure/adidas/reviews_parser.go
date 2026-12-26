package adidas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
)

var (
	ErrEmptyReviewsResponse = errors.New("reviews response is empty")
	ErrMissingReviewID      = errors.New("review ID is missing")
)

const defaultOverallRatingScale = 5

// REVIEW PAGE REPRESENTS ONE PAGINATED RESPONSE FROM ADIDAS

type ReviewPage struct {
	Reviews     []domain.ProductReview
	TotalPages  int
	NextURL     string
	PreviousURL string
}

// ADIDAS REVIEW RESPONSE REPRESENTS THE API RESPONSE STRUCTURE

type adidasReviewsResponse struct {
	Links struct {
		Next struct {
			Href string `json:"href"`
		} `json:"next"`
		Previous struct {
			Href string `json:"href"`
		} `json:"previous"`
	} `json:"_links"`

	Embedded struct {
		Reviews    []adidasReview `json:"reviews"`
		TotalPages int            `json:"totalPages"`
	} `json:"_embedded"`
}

// ADIDAS REVIEW REPRESENTS ONE REVIEW FROM THE API

type adidasReview struct {
	ReviewID              string         `json:"review_id"`
	Rating                float64        `json:"rating"`
	Text                  string         `json:"text"`
	Title                 string         `json:"title"`
	Username              string         `json:"username"`
	Recommendation        bool           `json:"recommendation"`
	VerifiedBuyer         bool           `json:"verified_buyer"`
	CreationDate          string         `json:"creation_date"`
	Ratings               []adidasRating `json:"ratings"`
	PositiveFeedbackCount int            `json:"positive_feedback_count"`
	NegativeFeedbackCount int            `json:"negative_feedback_count"`
}

// ADIDAS RATING REPRESENTS ONE REVIEW RATING DIMENSION

type adidasRating struct {
	ID         string  `json:"id"`
	Value      float64 `json:"value"`
	ValueRange float64 `json:"value_range"`
	ValueLabel string  `json:"value_label"`
	Label      string  `json:"label"`
}

// PARSE REVIEWS CONVERTS AN ADIDAS REVIEW RESPONSE INTO DOMAIN DATA

func ParseReviews(data []byte) (ReviewPage, error) {
	if len(data) == 0 {
		return ReviewPage{}, ErrEmptyReviewsResponse
	}

	// REMOVE UTF-8 BOM BEFORE JSON DECODING.
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	var response adidasReviewsResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return ReviewPage{}, fmt.Errorf("decode Adidas reviews response: %w", err)
	}

	page := ReviewPage{
		Reviews:     make([]domain.ProductReview, 0, len(response.Embedded.Reviews)),
		TotalPages:  response.Embedded.TotalPages,
		NextURL:     response.Links.Next.Href,
		PreviousURL: response.Links.Previous.Href,
	}

	for index, review := range response.Embedded.Reviews {
		parsedReview, err := mapAdidasReview(review)
		if err != nil {
			return ReviewPage{}, fmt.Errorf("parse review at index %d: %w", index, err)
		}

		page.Reviews = append(page.Reviews, parsedReview)
	}

	return page, nil
}

// MAP ADIDAS REVIEW CONVERTS API DATA INTO THE DOMAIN MODEL

func mapAdidasReview(source adidasReview) (domain.ProductReview, error) {
	if source.ReviewID == "" {
		return domain.ProductReview{}, ErrMissingReviewID
	}

	createdAt, err := time.Parse(time.RFC3339Nano, source.CreationDate)
	if err != nil {
		return domain.ProductReview{}, fmt.Errorf(
			"parse review creation date %q: %w",
			source.CreationDate,
			err,
		)
	}

	review := domain.ProductReview{
		ReviewID:   source.ReviewID,
		ReviewerID: source.Username,
		Date:       createdAt,
		Rating: domain.Rating{
			Value: source.Rating,
			Scale: defaultOverallRatingScale,
		},
		Title:                 source.Title,
		Body:                  source.Text,
		Recommendation:        source.Recommendation,
		VerifiedBuyer:         source.VerifiedBuyer,
		PositiveFeedbackCount: source.PositiveFeedbackCount,
		NegativeFeedbackCount: source.NegativeFeedbackCount,
		Dimensions:            make([]domain.RatingDimension, 0, len(source.Ratings)),
	}

	for _, rating := range source.Ratings {
		review.Dimensions = append(review.Dimensions, domain.RatingDimension{
			ID:   rating.ID,
			Name: rating.Label,
			Rating: domain.Rating{
				Value: rating.Value,
				Scale: rating.ValueRange,
			},
			ValueLabel: rating.ValueLabel,
		})
	}

	return review, nil
}
