package domain

import "time"

// PRODUCT CANDIDATE REPRESENTS A PRODUCT DISCOVERED FROM A LISTING PAGE

type ProductCandidate struct {
	ProductNumber string
	ProductURL    string
	Category      string
	DiscoveredAt  time.Time
}
