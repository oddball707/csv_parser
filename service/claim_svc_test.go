package service

import (
	"testing"
)

func TestIsHeaderValid(t *testing.T) {
	valid := []string{"claim_id", "patient_id", "provider_npi", "service_date", "cpt_code", "diagnosis_codes", "amount", "currency"}
	invalidLen := []string{"claim_id", "patient_id"}
	invalidOrder := []string{"patient_id", "claim_id", "provider_npi", "service_date", "cpt_code", "diagnosis_codes", "amount", "currency"}
	invalidValue := []string{"claim_id", "patient_id", "provider_npi", "service_date", "cpt_code", "diagnosis_codes", "amount", "currenc"} // typo

	tests := []struct {
		name   string
		header []string
		want   bool
	}{
		{"valid header", valid, true},
		{"invalid length", invalidLen, false},
		{"invalid order", invalidOrder, false},
		{"invalid value", invalidValue, false},
		{"empty header", []string{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isHeaderValid(tt.header)
			if got != tt.want {
				t.Errorf("isHeaderValid(%v) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}
