package application

import (
	productdomain "github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
	reviewdomain "github.com/Developer-Soriful/adidas-crawler/internal/review/domain"
	sizedomain "github.com/Developer-Soriful/adidas-crawler/internal/size/domain"
)

type ProductExportData struct {
	Product       productdomain.Product
	Stock         sizedomain.ProductStock
	SizeGuide     sizedomain.SizeGuide
	ReviewSummary reviewdomain.ProductReviewSummary
	Reviews       []reviewdomain.ProductReview
}
