package domain

import "time"

// RATING REPRESENTS A NUMERICAL RATING AND ITS SCALE

type Rating struct {
	Value float64
	Scale float64
}

// RATING DIMENSION REPRESENTS A SPECIFIC REVIEW CRITERION

type RatingDimension struct {
	ID         string
	Name       string
	Rating     Rating
	ValueLabel string
}

// PRODUCT REVIEW SUMMARY CONTAINS AGGREGATE REVIEW INFORMATION

type ProductReviewSummary struct {
	OverallRating       *Rating
	ReviewCount         int
	RecommendedRate     *float64
	RecommendedCount    *int
	NotRecommendedCount *int
	Dimensions          []RatingDimension
}

// PRODUCT REVIEW REPRESENTS ONE INDIVIDUAL CUSTOMER REVIEW

type ProductReview struct {
	ReviewID              string
	ReviewerID            string
	Date                  time.Time
	Rating                Rating
	Title                 string
	Body                  string
	Dimensions            []RatingDimension
	Recommendation        bool
	VerifiedBuyer         bool
	PositiveFeedbackCount int
	NegativeFeedbackCount int
}
