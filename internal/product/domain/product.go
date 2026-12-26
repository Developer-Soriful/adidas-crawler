package domain

import "time"

// For JPY
type Money struct {
	Amount   int64
	Currency string
}

// ProductImage represents an image associated with a product
type ProductImage struct {
	URL string
	Alt string
}

// ProductDescription represents the description of a product
type ProductDescription struct {
	Title           string
	Summary         string
	Details         []string
	SpecialFeatures []SpecialFeature
}

// SpecialFeature represents a specific product feature
type SpecialFeature struct {
	Name        string
	Description string
}

// the current product.

type CoordinatedProduct struct {
	ProductNumber string
	Name          string
	URL           string
	ImageURL      string
	Price         *Money
}

// Product represents the core product information

type Product struct {
	ProductNumber string
	URL           string
	Name          string
	Categories    []string

	Images              []ProductImage
	Price               *Money
	Description         *ProductDescription
	CoordinatedProducts []CoordinatedProduct

	Keywords  []string
	CrawledAt time.Time

	ModelNumber  string
	Gender       string
	Color        string
	SizeCategory string
	ProductTypes []string

	CareInstructions      []CareInstruction
	ExtraCareInstructions []string
}

// CareInstruction represents care instructions for a product
type CareInstruction struct {
	Code        string
	Description string
}
