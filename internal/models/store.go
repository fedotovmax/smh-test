package models

type Store struct {
	StoreName  string  `json:"store_name"`
	Items      []Item  `json:"items"`
	StoreTotal float64 `json:"store_total"`
}
