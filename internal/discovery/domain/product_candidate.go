package domain

import "time"

// ProductCandidate represents a product discovered from a listing page.
type ProductCandidate struct {
	ProductNumber string
	ProductURL    string
	Category      string
	Name          string
	ImageURL      string
	Price         *float64
	Currency      string
	Rating        *float64
	ReviewCount   *int
	DiscoveredAt  time.Time
}
