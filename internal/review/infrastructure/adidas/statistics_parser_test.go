package adidas

import (
	"os"
	"testing"
)

func TestParseReviewStatisticsFixture(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/product_review_statistics_HB9386.json")
	if err != nil {
		t.Fatalf("read statistics fixture: %v", err)
	}

	summary, err := ParseReviewStatistics(data)
	if err != nil {
		t.Fatalf("ParseReviewStatistics() error = %v", err)
	}

	if summary.ReviewCount != 676 {
		t.Errorf("expected 676 reviews, got %d", summary.ReviewCount)
	}

	if summary.OverallRating == nil {
		t.Fatal("expected overall rating")
	}

	if summary.OverallRating.Value != 4.6 {
		t.Errorf("expected overall rating 4.6, got %v", summary.OverallRating.Value)
	}

	if summary.OverallRating.Scale != 5 {
		t.Errorf("expected rating scale 5, got %v", summary.OverallRating.Scale)
	}

	if summary.RecommendedCount != 634 {
		t.Errorf("expected 634 recommended, got %d", summary.RecommendedCount)
	}

	if summary.NotRecommendedCount != 42 {
		t.Errorf("expected 42 not recommended, got %d", summary.NotRecommendedCount)
	}

	if summary.RecommendedRate == nil {
		t.Fatal("expected recommended rate")
	}

	expectedRate := float64(634) / 676 * 100
	if *summary.RecommendedRate < expectedRate-0.001 ||
		*summary.RecommendedRate > expectedRate+0.001 {
		t.Errorf("expected recommended rate %.3f, got %.3f", expectedRate, *summary.RecommendedRate)
	}

	if len(summary.Dimensions) != 4 {
		t.Fatalf("expected 4 rating dimensions, got %d", len(summary.Dimensions))
	}

	expectedDimensions := map[string]float64{
		"Fit":     3.1,
		"Length":  3.2,
		"Comfort": 4.3,
		"Quality": 4.1,
	}

	for _, dimension := range summary.Dimensions {
		expected, exists := expectedDimensions[dimension.ID]
		if !exists {
			t.Errorf("unexpected rating dimension: %s", dimension.ID)
			continue
		}

		if dimension.Rating.Value != expected {
			t.Errorf(
				"dimension %s: expected %.1f, got %.1f",
				dimension.ID,
				expected,
				dimension.Rating.Value,
			)
		}
	}
}

func TestParseReviewStatisticsEmptyInput(t *testing.T) {
	_, err := ParseReviewStatistics(nil)

	if err != ErrEmptyStatisticsResponse {
		t.Errorf("expected ErrEmptyStatisticsResponse, got %v", err)
	}
}

func TestParseReviewStatisticsInvalidJSON(t *testing.T) {
	_, err := ParseReviewStatistics([]byte(`{"statistics":`))

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}
