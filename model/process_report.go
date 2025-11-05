package model

type ProcessReport struct {
	TotalClaims   int                `json:"total_claims"`
	SkippedRows   int                `json:"skipped_rows"`
	ByProviderNPI map[string]Summary `json:"by_provider_npi"`
	ByCPTCode     map[string]Summary `json:"by_cpt_code"`
	TotalAmount   float64            `json:"total_amount"`
}

type Summary struct {
	Count       int     `json:"count"`
	TotalAmount float64 `json:"total_amount"`
}
