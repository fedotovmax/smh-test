package models

type PurchaseReport struct {
	Stores     []Store `json:"stores"`
	GrandTotal float64 `json:"grand_total"`
}
