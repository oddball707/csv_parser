package model

type ConvertReport struct {
	TotalClaims int            `json:"total_claims"`
	Converted   int            `json:"converted"`
	Failed      int            `json:"failed"`
	Errors      []*ErrorDetail `json:"errors"`
	Claims      []*Claim       `json:"claims"`
}
