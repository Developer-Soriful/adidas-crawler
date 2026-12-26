package adidas

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Developer-Soriful/adidas-crawler/internal/product/domain"
)

var (
	ErrEmptyProductDetail = errors.New("product detail response is empty")
	ErrMissingProductID   = errors.New("product detail is missing product_id")
)

type productDetailResponse struct {
	ProductID     string `json:"product_id"`
	ProductName   string `json:"product_name"`
	ProductURL    string `json:"product_url"`
	Category      string `json:"category"`
	Subtitle      string `json:"subtitle"`
	OriginalPrice int64  `json:"original_price"`
	Currency      string `json:"display_currency"`

	Description struct {
		Title    string   `json:"title"`
		Subtitle string   `json:"subtitle"`
		Text     string   `json:"text"`
		Image    string   `json:"image"`
		Bullets  []string `json:"bullets"`
	} `json:"description"`

	Embedded struct {
		ThumbnailImage struct {
			Href string `json:"href"`
		} `json:"thumbnail_image"`

		Content struct {
			Native struct {
				Reviews struct {
					Href string `json:"href"`
				} `json:"reviews"`
			} `json:"native"`
		} `json:"content"`
	} `json:"_embedded"`

	ModelNumber  string   `json:"model_number"`
	Gender       string   `json:"gender"`
	Color        string   `json:"color"`
	SizeCategory string   `json:"size_category"`
	ProductTypes []string `json:"product_types"`

	MaterialCare struct {
		Care struct {
			Instructions      []domain.CareInstruction `json:"instructions"`
			ExtraInstructions []string                 `json:"extra_instructions"`
		} `json:"care"`
	} `json:"material_care"`
}

type ProductDetailResult struct {
	Product         domain.Product
	StatisticsURL   string
	FirstReviewsURL string
}

func ParseProductDetailWithMetadata(data []byte) (ProductDetailResult, error) {
	product, err := ParseProductDetail(data)
	if err != nil {
		return ProductDetailResult{}, err
	}

	var response productDetailResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return ProductDetailResult{}, fmt.Errorf(
			"decode product detail metadata: %w",
			err,
		)
	}

	statisticsPath := strings.TrimSpace(
		response.Embedded.Content.Native.Reviews.Href,
	)

	result := ProductDetailResult{
		Product: product,
	}

	if statisticsPath != "" {
		result.StatisticsURL = "https://www.adidas.jp" + statisticsPath
	}

	if product.ProductNumber != "" {
		result.FirstReviewsURL = "https://www.adidas.jp/gw/prd/reviews/" +
			product.ProductNumber
	}

	return result, nil
}

func ParseProductDetail(data []byte) (domain.Product, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return domain.Product{}, ErrEmptyProductDetail
	}

	var response productDetailResponse

	if err := json.Unmarshal(data, &response); err != nil {
		return domain.Product{}, fmt.Errorf(
			"decode product detail response: %w",
			err,
		)
	}

	productID := strings.TrimSpace(response.ProductID)
	if productID == "" {
		return domain.Product{}, ErrMissingProductID
	}

	product := domain.Product{
		ProductNumber: productID,
		URL:           strings.TrimSpace(response.ProductURL),
		Name:          strings.TrimSpace(response.ProductName),
		Price: &domain.Money{
			Amount:   response.OriginalPrice,
			Currency: strings.TrimSpace(response.Currency),
		},
		Description: &domain.ProductDescription{
			Title:   firstNonEmpty(response.Description.Title, response.ProductName),
			Summary: strings.TrimSpace(response.Description.Text),
			Details: cleanStrings(response.Description.Bullets),
		},
		CrawledAt:             time.Now().UTC(),
		ModelNumber:           strings.TrimSpace(response.ModelNumber),
		Gender:                strings.TrimSpace(response.Gender),
		Color:                 strings.TrimSpace(response.Color),
		SizeCategory:          strings.TrimSpace(response.SizeCategory),
		ProductTypes:          cleanStrings(response.ProductTypes),
		CareInstructions:      response.MaterialCare.Care.Instructions,
		ExtraCareInstructions: cleanStrings(response.MaterialCare.Care.ExtraInstructions),
	}

	product.Categories = cleanStrings([]string{
		response.Category,
		response.Subtitle,
	})

	imageURLs := []string{
		response.Description.Image,
		response.Embedded.ThumbnailImage.Href,
	}

	seenImages := make(map[string]struct{})

	for _, imageURL := range imageURLs {
		imageURL = strings.TrimSpace(imageURL)
		if imageURL == "" {
			continue
		}

		if _, exists := seenImages[imageURL]; exists {
			continue
		}

		seenImages[imageURL] = struct{}{}

		product.Images = append(product.Images, domain.ProductImage{
			URL: imageURL,
		})
	}

	return product, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}

	return ""
}

func cleanStrings(values []string) []string {
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}

	return result
}
