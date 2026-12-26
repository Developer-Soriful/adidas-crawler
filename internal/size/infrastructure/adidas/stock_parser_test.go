package adidas

import (
	"errors"
	"os"
	"testing"
)

func TestParseProductStockFixture(t *testing.T) {
	data, err := os.ReadFile("../../../../testdata/product_stock_HB9386.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	stock, err := ParseProductStock(data)
	if err != nil {
		t.Fatalf("ParseProductStock() error = %v", err)
	}

	if stock.ProductNumber != "HB9386" {
		t.Errorf("ProductNumber = %q, want HB9386", stock.ProductNumber)
	}

	if stock.Status != "OUT_OF_STOCK" {
		t.Errorf("Status = %q, want OUT_OF_STOCK", stock.Status)
	}

	if len(stock.Variants) != 11 {
		t.Fatalf("Variants length = %d, want 11", len(stock.Variants))
	}

	for _, variant := range stock.Variants {
		if variant.SKU == "" {
			t.Error("variant SKU should not be empty")
		}

		if variant.Label == "" {
			t.Error("variant label should not be empty")
		}

		if variant.Available {
			t.Errorf("variant %s should not be available", variant.SKU)
		}

		if variant.StockStatus != "OUT_OF_STOCK" {
			t.Errorf(
				"variant %s status = %q, want OUT_OF_STOCK",
				variant.SKU,
				variant.StockStatus,
			)
		}

		if variant.Quantity != 0 {
			t.Errorf(
				"variant %s quantity = %d, want 0",
				variant.SKU,
				variant.Quantity,
			)
		}
	}
}

func TestParseProductStockEmptyInput(t *testing.T) {
	_, err := ParseProductStock(nil)

	if !errors.Is(err, ErrEmptyStockResponse) {
		t.Errorf("error = %v, want ErrEmptyStockResponse", err)
	}
}

func TestParseProductStockInvalidJSON(t *testing.T) {
	_, err := ParseProductStock([]byte(`{"product_id":`))

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}
}

func TestParseProductStockMissingProductID(t *testing.T) {
	data := []byte(`{
		"status": "OUT_OF_STOCK",
		"stock": []
	}`)

	_, err := ParseProductStock(data)

	if !errors.Is(err, ErrMissingProductID) {
		t.Errorf("error = %v, want ErrMissingProductID", err)
	}
}

func TestParseProductStockAvailableVariant(t *testing.T) {
	data := []byte(`{
		"product_id": "TEST123",
		"status": "IN_STOCK",
		"stock": [
			{
				"sku": "TEST123_760",
				"variation": "XS",
				"status": "IN_STOCK",
				"quantity": 5
			}
		]
	}`)

	stock, err := ParseProductStock(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(stock.Variants) != 1 {
		t.Fatalf("Variants length = %d, want 1", len(stock.Variants))
	}

	variant := stock.Variants[0]

	if !variant.Available {
		t.Error("expected variant to be available")
	}

	if variant.Quantity != 5 {
		t.Errorf("Quantity = %d, want 5", variant.Quantity)
	}
}
