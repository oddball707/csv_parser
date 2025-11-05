package model

import (
	"strconv"
	"strings"
	"time"
)

type Claim struct {
	ID             string    `json:"claim_id"`
	PatientID      string    `json:"patient_id"`
	ProviderNPI    string    `json:"provider_npi"`
	ServiceDate    time.Time `json:"service_date"`
	CPTCode        string    `json:"cpt_code"`
	DiagnosisCodes string    `json:"diagnosis_codes"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
}

func (c *Claim) Validate() *ErrorDetail {
	if c.ID == "" {
		return &ErrorDetail{
			Message: "Claim ID is required"}
	}
	if c.PatientID == "" {
		return &ErrorDetail{
			Message: "Patient ID is required",
			Field:   "patient_id",
		}
	}
	if c.ProviderNPI == "" {
		return &ErrorDetail{
			Message: "Provider NPI is required",
			Field:   "provider_npi",
		}
	} else if len(c.ProviderNPI) != 10 || !isAllDigits(c.ProviderNPI) {
		return &ErrorDetail{
			Message: "Provider NPI must be 10 digits",
			Field:   "provider_npi",
		}
	}
	if c.ServiceDate.IsZero() {
		return &ErrorDetail{
			Message: "Service date is required",
			Field:   "service_date",
		}
	}
	if c.CPTCode == "" {
		return &ErrorDetail{
			Message: "CPT code is required",
			Field:   "cpt_code",
		}
	} else if len(c.CPTCode) != 5 || !isAllAlphaNumeric(c.CPTCode) {
		return &ErrorDetail{
			Message: "CPT code must be 5 alphanumeric characters",
			Field:   "cpt_code",
		}
	}
	if err := validateDiagnosisCodes(c.DiagnosisCodes); err != nil {
		return err
	}
	if c.Amount <= 0 {
		return &ErrorDetail{
			Message: "Amount must be positive",
			Field:   "amount",
		}
	}
	if c.Currency != "" {
		return ValidateISO4217CurrencyCode(c.Currency)
	}
	return nil
}

// validateDiagnosisCodes checks if the diagnosis codes string is valid.
// For example, it can check if codes are comma-separated and each code is alphanumeric and of a certain length.
func validateDiagnosisCodes(codes string) *ErrorDetail {
	if codes == "" {
		return nil // Allow empty diagnosis codes, or return an error if required
	}
	for _, code := range splitDiagnosisCodes(codes) {
		firstLetter := code[0]
		if !(firstLetter >= 'A' && firstLetter <= 'Z') && !(firstLetter >= 'a' && firstLetter <= 'z') {
			return &ErrorDetail{
				Message: "Each diagnosis code must start with a letter",
				Field:   "diagnosis_codes",
			}
		}
		if len(code) > 1 {
			if _, err := strconv.ParseFloat(code[1:], 64); err != nil {
				return &ErrorDetail{
					Message: "Diagnosis code must contain a valid float after the first letter",
					Field:   "diagnosis_codes",
				}
			}
		}
	}
	return nil
}

// splitDiagnosisCodes splits the diagnosis codes string by comma and trims spaces.
func splitDiagnosisCodes(codes string) []string {
	var result []string
	for _, code := range strings.Split(codes, ";") {
		trimmed := strings.TrimSpace(code)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// ValidateISO4217CurrencyCode checks if the currency code is a valid ISO 4217 code.
func ValidateISO4217CurrencyCode(code string) *ErrorDetail {
	// List of common ISO 4217 currency codes
	validCodes := map[string]struct{}{
		"USD": {}, "EUR": {}, "GBP": {}, "JPY": {}, "CAD": {}, "AUD": {}, "CHF": {}, "CNY": {}, "INR": {}, "BRL": {},
		// Add more codes as needed
	}
	if len(code) != 3 || !isAllAlpha(code) {
		return &ErrorDetail{
			Message: "Currency code must be a 3-letter ISO 4217 code",
			Field:   "currency",
		}
	}
	code = strings.ToUpper(code)
	if _, ok := validCodes[code]; !ok {
		return &ErrorDetail{
			Message: "Currency code is not a valid ISO 4217 code",
			Field:   "currency",
		}
	}
	return nil
}
