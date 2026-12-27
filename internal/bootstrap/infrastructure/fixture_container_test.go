package infrastructure

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestFixtureContainer_ExportsExpectedWorkbook(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata")
	outputPath := filepath.Join(t.TempDir(), "fixture.xlsx")

	container, err := NewFixtureContainer(1, fixtureDir)
	if err != nil {
		t.Fatalf("NewFixtureContainer() error = %v", err)
	}

	report, err := container.CrawlProducts.Execute(
		context.Background(),
		250,
		outputPath,
	)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if report.DiscoveredCount != 245 {
		t.Errorf("DiscoveredCount = %d, want 245", report.DiscoveredCount)
	}

	if report.ExportedCount != 245 {
		t.Errorf("ExportedCount = %d, want 245", report.ExportedCount)
	}

	if len(report.Failures) != 245 {
		t.Fatalf("Failures = %d, want 245", len(report.Failures))
	}

	for _, failure := range report.Failures {
		if failure.Stage != "product_detail" {
			t.Errorf("failure stage = %q, want product_detail", failure.Stage)
		}
	}

	file, err := excelize.OpenFile(outputPath)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}
	defer file.Close()

	expectedRows := map[string]int{
		"Products":             246,
		"Sizes":                1,
		"Reviews":              1,
		"Review Summary":       128,
		"Coordinated Products": 1,
	}

	for sheet, expected := range expectedRows {
		rows, err := file.GetRows(sheet)
		if err != nil {
			t.Fatalf("GetRows(%q) error = %v", sheet, err)
		}

		if len(rows) != expected {
			t.Errorf("Sheet %q has %d rows, want %d", sheet, len(rows), expected)
		}
	}

	products, err := file.GetRows("Products")
	if err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]struct{}, 245)

	for i, row := range products[1:] {
		if len(row) == 0 || row[0] == "" {
			t.Errorf("product row %d has empty product number", i+2)
			continue
		}

		productNumber := row[0]

		if _, exists := seen[productNumber]; exists {
			t.Errorf("duplicate product number %q", productNumber)
		}

		seen[productNumber] = struct{}{}

		if productNumber == "HB9386" {
			t.Error("HB9386 must not be attached to listing products")
		}
	}

	if len(seen) != 245 {
		t.Errorf("unique products = %d, want 245", len(seen))
	}

	summaries, err := file.GetRows("Review Summary")
	if err != nil {
		t.Fatal(err)
	}

	summaryProducts := make(map[string]struct{}, len(summaries)-1)

	for i, row := range summaries[1:] {
		if len(row) == 0 || row[0] == "" {
			t.Errorf("review summary row %d has empty product number", i+2)
			continue
		}

		productNumber := row[0]

		if productNumber == "HB9386" {
			t.Error("HB9386 review summary must not be attached to listing products")
		}

		if _, exists := seen[productNumber]; !exists {
			t.Errorf("review summary product %q does not exist in Products sheet", productNumber)
		}

		if _, exists := summaryProducts[productNumber]; exists {
			t.Errorf("duplicate review summary for product %q", productNumber)
		}

		summaryProducts[productNumber] = struct{}{}
	}

	for row := 2; row <= len(summaries); row++ {
		for _, column := range []string{"E", "F", "G"} {
			cell := fmt.Sprintf("%s%d", column, row)
			got, err := file.GetCellValue("Review Summary", cell)
			if err != nil {
				t.Fatalf("GetCellValue(Review Summary.%s) error = %v", cell, err)
			}

			if got != "" {
				t.Errorf(
					"Review Summary.%s = %q, want blank for unavailable recommendation data",
					cell,
					got,
				)
			}
		}
	}
}
