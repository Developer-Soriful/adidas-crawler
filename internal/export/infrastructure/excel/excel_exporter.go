package excel

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Developer-Soriful/adidas-crawler/internal/export/application"
	productdomain "github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
	reviewdomain "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
	sizedomain "github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

type ExcelExporter struct{}

func NewExcelExporter() *ExcelExporter {
	return &ExcelExporter{}
}

var _ application.Exporter = (*ExcelExporter)(nil)

func (e *ExcelExporter) Export(
	ctx context.Context,
	data []application.ProductExportData,
	outputPath string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if len(data) == 0 {
		return errors.New("no product data to export")
	}

	outputPath = strings.TrimSpace(outputPath)
	if outputPath == "" {
		return errors.New("output path is required")
	}

	if strings.ToLower(filepath.Ext(outputPath)) != ".xlsx" {
		return errors.New("output path must have .xlsx extension")
	}

	wb, err := newWorkbook()
	if err != nil {
		return fmt.Errorf("create workbook: %w", err)
	}
	defer wb.file.Close()

	for _, item := range data {
		if err := ctx.Err(); err != nil {
			return err
		}

		productNumber := item.Product.ProductNumber

		if err := writeProduct(wb, item.Product); err != nil {
			return fmt.Errorf("export product %s: %w", productNumber, err)
		}

		if err := writeSizes(
			wb,
			item.Product,
			item.Stock,
			item.SizeGuide,
		); err != nil {
			return fmt.Errorf("export sizes for product %s: %w", productNumber, err)
		}

		if err := writeReviews(
			wb,
			item.Reviews,
			productNumber,
		); err != nil {
			return fmt.Errorf("export reviews for product %s: %w", productNumber, err)
		}

		if err := writeReviewSummary(
			wb,
			productNumber,
			item.ReviewSummary,
		); err != nil {
			return fmt.Errorf("export review summary for product %s: %w", productNumber, err)
		}

		if err := writeCoordinatedProducts(wb, item.Product); err != nil {
			return fmt.Errorf("export coordinated products for %s: %w", productNumber, err)
		}

	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := wb.file.SaveAs(outputPath); err != nil {
		return fmt.Errorf("save Excel workbook: %w", err)
	}

	return nil
}

func writeProduct(
	wb *workbook,
	product productdomain.Product,
) error {
	var descriptionTitle, summary, details, features string

	if product.Description != nil {
		descriptionTitle = product.Description.Title
		summary = product.Description.Summary
		details = strings.Join(product.Description.Details, "; ")

		values := make([]string, 0, len(product.Description.SpecialFeatures))

		for _, feature := range product.Description.SpecialFeatures {
			values = append(values, feature.Name+": "+feature.Description)
		}

		features = strings.Join(values, "; ")
	}

	var price interface{}
	var currency string

	if product.Price != nil {
		price = product.Price.Amount
		currency = product.Price.Currency
	}

	careInstructions := make([]string, 0, len(product.CareInstructions))

	for _, instruction := range product.CareInstructions {
		careInstructions = append(
			careInstructions,
			instruction.Code+": "+instruction.Description,
		)
	}

	return wb.appendRow("Products", []interface{}{
		product.ProductNumber,
		product.URL,
		strings.Join(product.Categories, " > "),
		product.Name,
		imageURLs(product.Images),
		price,
		currency,
		product.ModelNumber,
		product.Gender,
		product.Color,
		product.SizeCategory,
		strings.Join(product.ProductTypes, ", "),
		descriptionTitle,
		summary,
		details,
		features,
		strings.Join(careInstructions, "; "),
		strings.Join(product.ExtraCareInstructions, "; "),
		strings.Join(product.Keywords, ", "),
		formatTime(product.CrawledAt),
	})
}

func writeSizes(
	wb *workbook,
	product productdomain.Product,
	stock sizedomain.ProductStock,
	sizeGuide sizedomain.SizeGuide,
) error {
	variantKey := func(variant sizedomain.SizeVariant) string {
		if sku := strings.TrimSpace(variant.SKU); sku != "" {
			return "sku:" + sku
		}

		if label := strings.TrimSpace(variant.Label); label != "" {
			return "label:" + strings.ToLower(label)
		}

		return ""
	}

	guideVariants := make(map[string]sizedomain.SizeVariant)

	for _, variant := range sizeGuide.Variants {
		key := variantKey(variant)
		if key != "" {
			guideVariants[key] = variant
		}
	}

	writeVariant := func(
		variant sizedomain.SizeVariant,
		measurements []sizedomain.Measurement,
	) error {
		writeRow := func(measurement sizedomain.Measurement) error {
			return wb.appendRow("Sizes", []interface{}{
				product.ProductNumber,
				product.URL,
				sizeGuide.SenseOfSize,
				variant.SKU,
				variant.Label,
				variant.Available,
				variant.StockStatus,
				variant.Quantity,
				measurement.Name,
				measurement.Value,
				measurement.Unit,
			})
		}

		if len(measurements) == 0 {
			return wb.appendRow("Sizes", []interface{}{
				product.ProductNumber,
				product.URL,
				sizeGuide.SenseOfSize,
				variant.SKU,
				variant.Label,
				variant.Available,
				variant.StockStatus,
				variant.Quantity,
				"",
				"",
				"",
			})
		}

		for _, measurement := range measurements {
			if err := writeRow(measurement); err != nil {
				return err
			}
		}

		return nil
	}

	processed := make(map[string]bool)

	for _, stockVariant := range stock.Variants {
		measurements := stockVariant.Measurements
		key := variantKey(stockVariant)

		if guideVariant, exists := guideVariants[key]; key != "" && exists {
			measurements = guideVariant.Measurements

			if stockVariant.SKU == "" {
				stockVariant.SKU = guideVariant.SKU
			}

			if stockVariant.Label == "" {
				stockVariant.Label = guideVariant.Label
			}

			processed[key] = true
		}

		if err := writeVariant(stockVariant, measurements); err != nil {
			return err
		}
	}

	for _, guideVariant := range sizeGuide.Variants {
		key := variantKey(guideVariant)

		if key != "" && processed[key] {
			continue
		}

		if err := writeVariant(guideVariant, guideVariant.Measurements); err != nil {
			return err
		}
	}

	return nil
}

func writeReviews(
	wb *workbook,
	reviews []reviewdomain.ProductReview,
	productNumber string,
) error {
	for _, review := range reviews {
		if err := wb.appendRow("Reviews", []interface{}{
			productNumber,
			review.ReviewID,
			review.ReviewerID,
			formatTime(review.Date),
			review.Rating.Value,
			review.Rating.Scale,
			review.Title,
			review.Body,
			dimensionValue(review.Dimensions, "fit"),
			dimensionValue(review.Dimensions, "length"),
			dimensionValue(review.Dimensions, "quality", "material"),
			dimensionValue(review.Dimensions, "comfort"),
			review.Recommendation,
			review.VerifiedBuyer,
		}); err != nil {
			return err
		}
	}

	return nil
}

func writeReviewSummary(
	wb *workbook,
	productNumber string,
	summary reviewdomain.ProductReviewSummary,
) error {
	if summary.OverallRating == nil &&
		summary.ReviewCount == 0 &&
		summary.RecommendedRate == nil &&
		summary.RecommendedCount == nil &&
		summary.NotRecommendedCount == nil &&
		len(summary.Dimensions) == 0 {
		return nil
	}
	var (
		overallRating, ratingScale, recommendedRate interface{}
		recommendedCount, notRecommendedCount       interface{}
	)

	if summary.OverallRating != nil {
		overallRating = summary.OverallRating.Value
		ratingScale = summary.OverallRating.Scale
	}

	if summary.RecommendedRate != nil {
		recommendedRate = *summary.RecommendedRate
	}

	if summary.RecommendedCount != nil {
		recommendedCount = *summary.RecommendedCount
	}

	if summary.NotRecommendedCount != nil {
		notRecommendedCount = *summary.NotRecommendedCount
	}

	return wb.appendRow("Review Summary", []interface{}{
		productNumber,
		overallRating,
		ratingScale,
		summary.ReviewCount,
		recommendedRate,
		recommendedCount,
		notRecommendedCount,
		dimensionValue(summary.Dimensions, "fit"),
		dimensionValue(summary.Dimensions, "length"),
		dimensionValue(summary.Dimensions, "quality", "material"),
		dimensionValue(summary.Dimensions, "comfort"),
	})
}

func writeCoordinatedProducts(
	wb *workbook,
	product productdomain.Product,
) error {
	for _, coordinated := range product.CoordinatedProducts {
		var price interface{}
		var currency string

		if coordinated.Price != nil {
			price = coordinated.Price.Amount
			currency = coordinated.Price.Currency
		}

		if err := wb.appendRow("Coordinated Products", []interface{}{
			product.ProductNumber,
			coordinated.ProductNumber,
			coordinated.Name,
			coordinated.URL,
			coordinated.ImageURL,
			price,
			currency,
		}); err != nil {
			return err
		}
	}

	return nil
}

func imageURLs(images []productdomain.ProductImage) string {
	values := make([]string, 0, len(images))

	for _, image := range images {
		if image.URL != "" {
			values = append(values, image.URL)
		}
	}

	return strings.Join(values, "; ")
}

func dimensionValue(
	dimensions []reviewdomain.RatingDimension,
	keywords ...string,
) interface{} {
	for _, dimension := range dimensions {
		name := strings.ToLower(dimension.Name + " " + dimension.ID)

		for _, keyword := range keywords {
			if strings.Contains(name, keyword) {
				return dimension.Rating.Value
			}
		}
	}

	return nil
}

func formatTime(value time.Time) interface{} {
	if value.IsZero() {
		return ""
	}

	return value.Format(time.RFC3339)
}
