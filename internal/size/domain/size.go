package domain

type Measurement struct {
	Name  string
	Value float64
	Unit  string
}

type SizeVariant struct {
	SKU          string
	Label        string
	Available    bool
	StockStatus  string
	Quantity     int
	Measurements []Measurement
}

type SizeGuide struct {
	SenseOfSize string
	Variants    []SizeVariant
}

type ProductStock struct {
	ProductNumber string
	Status        string
	Variants      []SizeVariant
}
