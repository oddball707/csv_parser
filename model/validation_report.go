package model

type ValidationReport struct {
	TotalClaims   int            `json:"total_claims"`
	ValidClaims   int            `json:"valid_claims"`
	InvalidClaims int            `json:"invalid_claims"`
	Errors        []*ErrorDetail `json:"errors"`
}

type ErrorDetail struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}
