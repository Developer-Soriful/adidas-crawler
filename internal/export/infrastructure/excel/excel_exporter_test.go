package excel

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/Developer-Soriful/adidas-crawler/internal/export/application"
	productdomain "github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
	reviewdomain "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
	sizedomain "github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

func TestExcelExporter_Export(t *testing.T) {
	t.Run("exports all workbook sheets and product data", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "products.xlsx")

		exporter := NewExcelExporter()

		data := []application.ProductExportData{
			newTestProductExportData("HB9386"),
			newTestProductExportData("JQ5838"),
		}

		err := exporter.Export(context.Background(), data, outputPath)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		if _, err := os.Stat(outputPath); err != nil {
			t.Fatalf("expected workbook file: %v", err)
		}

		file, err := excelize.OpenFile(outputPath)
		if err != nil {
			t.Fatalf("open generated workbook: %v", err)
		}
		defer file.Close()

		expectedSheets := []string{
			"Products",
			"Sizes",
			"Reviews",
			"Review Summary",
			"Coordinated Products",
		}

		actualSheets := file.GetSheetList()

		for _, sheet := range expectedSheets {
			if !containsString(actualSheets, sheet) {
				t.Errorf("missing worksheet %q", sheet)
			}
		}

		assertCell(t, file, "Products", "A1", "Product Number")
		assertCell(t, file, "Products", "D2", "Product HB9386")
		assertCell(t, file, "Products", "D3", "Product JQ5838")

		assertCell(t, file, "Sizes", "C2", "Runs true to size")
		assertCell(t, file, "Sizes", "D2", "HB9386_760")
		assertCell(t, file, "Sizes", "I2", "Chest")
		assertCell(t, file, "Sizes", "J2", "96")

		assertCell(t, file, "Reviews", "A1", "Product Number")
		assertCell(t, file, "Reviews", "B2", "review-1")
		assertCell(t, file, "Reviews", "C2", "reviewer-1")

		assertCell(t, file, "Review Summary", "A2", "HB9386")
		assertCell(t, file, "Review Summary", "B2", "4.5")
		assertCell(t, file, "Review Summary", "E2", "0.92")
		assertCell(t, file, "Review Summary", "F2", "9")
		assertCell(t, file, "Review Summary", "G2", "1")

		assertCell(t, file, "Coordinated Products", "A2", "HB9386")
		assertCell(t, file, "Coordinated Products", "B2", "COORD-001")
	})

	t.Run("leaves unavailable recommendation counts blank", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "unavailable-recommendations.xlsx")

		data := newTestProductExportData("HB9386")
		data.ReviewSummary.RecommendedRate = nil
		data.ReviewSummary.RecommendedCount = nil
		data.ReviewSummary.NotRecommendedCount = nil

		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{data},
			outputPath,
		)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		file := openTestWorkbook(t, outputPath)
		defer file.Close()

		assertCell(t, file, "Review Summary", "B2", "4.5")
		assertCell(t, file, "Review Summary", "D2", "10")
		assertCell(t, file, "Review Summary", "E2", "")
		assertCell(t, file, "Review Summary", "F2", "")
		assertCell(t, file, "Review Summary", "G2", "")
	})

	t.Run("preserves measured zero recommendation counts", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "zero-recommendations.xlsx")

		zeroRate := 0.0
		zeroCount := 0

		data := newTestProductExportData("HB9386")
		data.ReviewSummary.RecommendedRate = &zeroRate
		data.ReviewSummary.RecommendedCount = &zeroCount
		data.ReviewSummary.NotRecommendedCount = &zeroCount

		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{data},
			outputPath,
		)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		file := openTestWorkbook(t, outputPath)
		defer file.Close()

		assertCell(t, file, "Review Summary", "E2", "0")
		assertCell(t, file, "Review Summary", "F2", "0")
		assertCell(t, file, "Review Summary", "G2", "0")
	})

	t.Run("preserves size variants from stock and size guide", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "sizes.xlsx")

		data := newTestProductExportData("HB9386")

		data.Stock.Variants = []sizedomain.SizeVariant{
			{
				SKU:         "SKU-1",
				Label:       "M",
				Available:   true,
				StockStatus: "IN_STOCK",
				Quantity:    5,
			},
		}

		data.SizeGuide.Variants = []sizedomain.SizeVariant{
			{
				SKU:   "SKU-1",
				Label: "M",
				Measurements: []sizedomain.Measurement{
					{
						Name:  "Chest",
						Value: 96,
						Unit:  "cm",
					},
					{
						Name:  "Length",
						Value: 70,
						Unit:  "cm",
					},
				},
			},
			{
				SKU:   "SKU-2",
				Label: "L",
				Measurements: []sizedomain.Measurement{
					{
						Name:  "Chest",
						Value: 102,
						Unit:  "cm",
					},
				},
			},
		}

		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{data},
			outputPath,
		)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		file := openTestWorkbook(t, outputPath)
		defer file.Close()

		assertCell(t, file, "Sizes", "D2", "SKU-1")
		assertCell(t, file, "Sizes", "E2", "M")
		assertCell(t, file, "Sizes", "F2", "TRUE")
		assertCell(t, file, "Sizes", "I2", "Chest")
		assertCell(t, file, "Sizes", "J2", "96")

		assertCell(t, file, "Sizes", "D3", "SKU-1")
		assertCell(t, file, "Sizes", "I3", "Length")

		assertCell(t, file, "Sizes", "D4", "SKU-2")
		assertCell(t, file, "Sizes", "E4", "L")
		assertCell(t, file, "Sizes", "I4", "Chest")
	})

	t.Run("uses label fallback when SKU is unavailable", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "label-fallback.xlsx")

		data := newTestProductExportData("HB9386")

		data.Stock.Variants = []sizedomain.SizeVariant{
			{
				Label:       "M",
				Available:   true,
				StockStatus: "IN_STOCK",
				Quantity:    3,
			},
		}

		data.SizeGuide.Variants = []sizedomain.SizeVariant{
			{
				Label: "m",
				Measurements: []sizedomain.Measurement{
					{
						Name:  "Chest",
						Value: 96,
						Unit:  "cm",
					},
				},
			},
		}

		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{data},
			outputPath,
		)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		file := openTestWorkbook(t, outputPath)
		defer file.Close()

		assertCell(t, file, "Sizes", "E2", "M")
		assertCell(t, file, "Sizes", "I2", "Chest")
		assertCell(t, file, "Sizes", "J2", "96")

		rows, err := file.GetRows("Sizes")
		if err != nil {
			t.Fatalf("GetRows() error = %v", err)
		}

		if len(rows) != 2 {
			t.Fatalf("expected header and one data row, got %d rows", len(rows))
		}
	})

	t.Run("exports empty stock and size guide", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "empty-sizes.xlsx")

		data := newTestProductExportData("HB9386")
		data.Stock = sizedomain.ProductStock{
			ProductNumber: "HB9386",
			Status:        "OUT_OF_STOCK",
		}
		data.SizeGuide = sizedomain.SizeGuide{}

		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{data},
			outputPath,
		)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		file := openTestWorkbook(t, outputPath)
		defer file.Close()

		rows, err := file.GetRows("Sizes")
		if err != nil {
			t.Fatalf("GetRows() error = %v", err)
		}

		if len(rows) != 1 {
			t.Fatalf(
				"expected header only for empty stock and size guide, got %d rows",
				len(rows),
			)
		}
	})

	t.Run("rejects empty product data", func(t *testing.T) {
		err := NewExcelExporter().Export(
			context.Background(),
			nil,
			filepath.Join(t.TempDir(), "products.xlsx"),
		)

		if err == nil {
			t.Fatal("expected error for empty data")
		}
	})
	t.Run("exports blank measurement cells when measurements are unavailable", func(t *testing.T) {
		outputPath := filepath.Join(t.TempDir(), "blank-measurements.xlsx")

		data := newTestProductExportData("HB9386")
		data.Stock.Variants = []sizedomain.SizeVariant{
			{
				SKU:   "SKU-1",
				Label: "M",
			},
		}

		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{data},
			outputPath,
		)
		if err != nil {
			t.Fatalf("Export() error = %v", err)
		}

		file := openTestWorkbook(t, outputPath)
		defer file.Close()

		assertCell(t, file, "Sizes", "D2", "SKU-1")
		assertCell(t, file, "Sizes", "E2", "M")
		assertCell(t, file, "Sizes", "I2", "")
		assertCell(t, file, "Sizes", "J2", "")
		assertCell(t, file, "Sizes", "K2", "")
	})
	t.Run("rejects empty output path", func(t *testing.T) {
		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{
				newTestProductExportData("HB9386"),
			},
			" ",
		)

		if err == nil {
			t.Fatal("expected error for empty output path")
		}
	})

	t.Run("rejects non xlsx extension", func(t *testing.T) {
		err := NewExcelExporter().Export(
			context.Background(),
			[]application.ProductExportData{
				newTestProductExportData("HB9386"),
			},
			filepath.Join(t.TempDir(), "products.csv"),
		)

		if err == nil {
			t.Fatal("expected error for invalid extension")
		}
	})

	t.Run("returns context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := NewExcelExporter().Export(
			ctx,
			[]application.ProductExportData{
				newTestProductExportData("HB9386"),
			},
			filepath.Join(t.TempDir(), "products.xlsx"),
		)

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestWorkbook_AppendRow(t *testing.T) {
	wb, err := newWorkbook()
	if err != nil {
		t.Fatalf("newWorkbook() error = %v", err)
	}
	defer wb.file.Close()

	if err := wb.appendRow("Products", []interface{}{"HB9386"}); err != nil {
		t.Fatalf("first appendRow() error = %v", err)
	}

	if err := wb.appendRow("Products", []interface{}{"JQ5838"}); err != nil {
		t.Fatalf("second appendRow() error = %v", err)
	}

	if got := wb.nextRows["Products"]; got != 4 {
		t.Fatalf("next row = %d, want 4", got)
	}

	err = wb.appendRow("Unknown", []interface{}{"value"})
	if err == nil {
		t.Fatal("expected error for unknown worksheet")
	}
}

func TestDimensionValue(t *testing.T) {
	dimensions := []reviewdomain.RatingDimension{
		{
			ID:   "fit",
			Name: "Fit",
			Rating: reviewdomain.Rating{
				Value: 3.5,
				Scale: 5,
			},
		},
		{
			ID:   "comfort",
			Name: "Comfort",
			Rating: reviewdomain.Rating{
				Value: 4.5,
				Scale: 5,
			},
		},
	}

	tests := []struct {
		name     string
		keywords []string
		want     interface{}
	}{
		{
			name:     "find fit",
			keywords: []string{"fit"},
			want:     float64(3.5),
		},
		{
			name:     "find comfort",
			keywords: []string{"comfort"},
			want:     float64(4.5),
		},
		{
			name:     "missing dimension",
			keywords: []string{"length"},
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dimensionValue(dimensions, tt.keywords...)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dimensionValue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func newTestProductExportData(productNumber string) application.ProductExportData {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	overallRating := &reviewdomain.Rating{
		Value: 4.5,
		Scale: 5,
	}

	recommendedRate := 0.92
	recommendedCount := 9
	notRecommendedCount := 1

	return application.ProductExportData{
		Product: productdomain.Product{
			ProductNumber: productNumber,
			URL:           "https://www.adidas.jp/products/" + productNumber + "/",
			Name:          "Product " + productNumber,
			Categories:    []string{"Men", "Shoes"},
			Images: []productdomain.ProductImage{
				{
					URL: "https://assets.adidas.com/test.jpg",
					Alt: "Product image",
				},
			},
			Price: &productdomain.Money{
				Amount:   9889,
				Currency: "JPY",
			},
			Description: &productdomain.ProductDescription{
				Title:   "Product description",
				Summary: "Product summary",
				Details: []string{"Detail one", "Detail two"},
				SpecialFeatures: []productdomain.SpecialFeature{
					{
						Name:        "Material",
						Description: "Recycled polyester",
					},
				},
			},
			CoordinatedProducts: []productdomain.CoordinatedProduct{
				{
					ProductNumber: "COORD-001",
					Name:          "Coordinated product",
					URL:           "https://www.adidas.jp/products/COORD-001/",
					ImageURL:      "https://assets.adidas.com/coord.jpg",
					Price: &productdomain.Money{
						Amount:   5000,
						Currency: "JPY",
					},
				},
			},
			Keywords:     []string{"sportswear", "adidas"},
			CrawledAt:    now,
			ModelNumber:  "14245",
			Gender:       "M",
			Color:        "Blue",
			SizeCategory: "bottoms",
			ProductTypes: []string{"Pants"},
			CareInstructions: []productdomain.CareInstruction{
				{
					Code:        "B1",
					Description: "Machine wash",
				},
			},
			ExtraCareInstructions: []string{"Do not bleach"},
		},
		Stock: sizedomain.ProductStock{
			ProductNumber: productNumber,
			Status:        "IN_STOCK",
			Variants: []sizedomain.SizeVariant{
				{
					SKU:         productNumber + "_760",
					Label:       "M",
					Available:   true,
					StockStatus: "IN_STOCK",
					Quantity:    5,
				},
			},
		},
		SizeGuide: sizedomain.SizeGuide{
			SenseOfSize: "Runs true to size",
			Variants: []sizedomain.SizeVariant{
				{
					SKU:   productNumber + "_760",
					Label: "M",
					Measurements: []sizedomain.Measurement{
						{
							Name:  "Chest",
							Value: 96,
							Unit:  "cm",
						},
					},
				},
			},
		},
		ReviewSummary: reviewdomain.ProductReviewSummary{
			OverallRating:       overallRating,
			ReviewCount:         10,
			RecommendedRate:     &recommendedRate,
			RecommendedCount:    &recommendedCount,
			NotRecommendedCount: &notRecommendedCount,
			Dimensions: []reviewdomain.RatingDimension{
				{
					ID:   "fit",
					Name: "Fit",
					Rating: reviewdomain.Rating{
						Value: 3.5,
						Scale: 5,
					},
				},
			},
		},
		Reviews: []reviewdomain.ProductReview{
			{
				ReviewID:   "review-1",
				ReviewerID: "reviewer-1",
				Date:       now,
				Rating: reviewdomain.Rating{
					Value: 5,
					Scale: 5,
				},
				Title:          "Great product",
				Body:           "Comfortable and good quality",
				Recommendation: true,
				VerifiedBuyer:  true,
				Dimensions: []reviewdomain.RatingDimension{
					{
						ID:   "fit",
						Name: "Fit",
						Rating: reviewdomain.Rating{
							Value: 4,
							Scale: 5,
						},
					},
				},
			},
		},
	}
}

func openTestWorkbook(t *testing.T, path string) *excelize.File {
	t.Helper()

	file, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}

	return file
}

func assertCell(
	t *testing.T,
	file *excelize.File,
	sheet string,
	cell string,
	want string,
) {
	t.Helper()

	got, err := file.GetCellValue(sheet, cell)
	if err != nil {
		t.Fatalf("GetCellValue(%s.%s) error = %v", sheet, cell, err)
	}

	if got != want {
		t.Errorf("%s.%s = %q, want %q", sheet, cell, got, want)
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}

	return false
}
