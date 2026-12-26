package infrastructure

import (
	"context"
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

	if report.DiscoveredCount != 1 {
		t.Errorf("DiscoveredCount = %d, want 1", report.DiscoveredCount)
	}

	if report.ExportedCount != 1 {
		t.Errorf("ExportedCount = %d, want 1", report.ExportedCount)
	}

	if len(report.Failures) != 0 {
		t.Errorf("Failures = %d, want 0", len(report.Failures))
	}

	file, err := excelize.OpenFile(outputPath)
	if err != nil {
		t.Fatalf("OpenFile() error = %v", err)
	}
	defer file.Close()

	expectedRows := map[string]int{
		"Products":             2,
		"Sizes":                12,
		"Reviews":              21,
		"Review Summary":       2,
		"Coordinated Products": 1,
	}

	for sheet, expected := range expectedRows {
		rows, err := file.GetRows(sheet)
		if err != nil {
			t.Fatalf("GetRows(%q) error = %v", sheet, err)
		}

		if len(rows) != expected {
			t.Errorf(
				"Sheet %q has %d rows, want %d",
				sheet,
				len(rows),
				expected,
			)
		}
	}

	products, err := file.GetRows("Products")
	if err != nil {
		t.Fatal(err)
	}

	if products[1][0] != "HB9386" {
		t.Errorf("Product number = %q, want HB9386", products[1][0])
	}

	summary, err := file.GetRows("Review Summary")
	if err != nil {
		t.Fatal(err)
	}

	if summary[1][0] != "HB9386" {
		t.Errorf("Summary product number = %q, want HB9386", summary[1][0])
	}

	if summary[1][1] != "4.6" {
		t.Errorf("Overall rating = %q, want 4.6", summary[1][1])
	}

	if summary[1][3] != "676" {
		t.Errorf("Review count = %q, want 676", summary[1][3])
	}

	if summary[1][5] != "634" {
		t.Errorf("Recommended count = %q, want 634", summary[1][5])
	}
}
