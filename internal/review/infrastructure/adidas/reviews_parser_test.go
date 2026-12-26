package adidas

import (
	"os"
	"testing"
)

func TestParseReviewsFixture(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/product_reviews_HB9386.json")
	if err != nil {
		t.Fatalf("read reviews fixture: %v", err)
	}

	page, err := ParseReviews(data)
	if err != nil {
		t.Fatalf("ParseReviews() error = %v", err)
	}

	if len(page.Reviews) != 20 {
		t.Errorf("expected 20 reviews, got %d", len(page.Reviews))
	}

	if page.TotalPages != 68 {
		t.Errorf("expected 68 total pages, got %d", page.TotalPages)
	}

	if len(page.Reviews) == 0 {
		t.Fatal("expected at least one review")
	}

	first := page.Reviews[0]

	if first.ReviewID != "168789056" {
		t.Errorf("unexpected first review ID: %q", first.ReviewID)
	}

	if first.ReviewerID != "swet" {
		t.Errorf("unexpected first reviewer ID: %q", first.ReviewerID)
	}

	if first.Date.IsZero() {
		t.Error("expected a valid review date")
	}

	if first.Rating.Scale != 5 {
		t.Errorf("expected rating scale 5, got %v", first.Rating.Scale)
	}

	if len(first.Dimensions) == 0 {
		t.Error("expected review rating dimensions")
	}

	if page.NextURL == "" {
		t.Error("expected next page URL")
	}

	if page.PreviousURL == "" {
		t.Error("expected previous page URL")
	}
}

func TestParseReviewsEmptyInput(t *testing.T) {
	_, err := ParseReviews(nil)

	if err != ErrEmptyReviewsResponse {
		t.Errorf("expected ErrEmptyReviewsResponse, got %v", err)
	}
}

func TestParseReviewsInvalidJSON(t *testing.T) {
	_, err := ParseReviews([]byte(`{"reviews":`))

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}
