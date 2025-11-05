package model

import (
	"testing"
	"time"
)

func TestValidateISO4217CurrencyCode(t *testing.T) {
	tests := []struct {
		code     string
		wantErr  bool
		errField string
	}{
		{"USD", false, ""},
		{"EUR", false, ""},
		{"JPY", false, ""},
		{"CAD", false, ""},
		{"usd", false, ""},
		{"eur", false, ""},
		{"ABC", true, "currency"},  // not in validCodes
		{"US", true, "currency"},   // too short
		{"USDA", true, "currency"}, // too long
		{"US1", true, "currency"},  // not all alpha
		{"", true, "currency"},     // empty
		{"123", true, "currency"},  // not alpha
		{"BRL", false, ""},
		{"INR", false, ""},
		{"CNY", false, ""},
	}

	for _, tt := range tests {
		err := ValidateISO4217CurrencyCode(tt.code)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ValidateISO4217CurrencyCode(%q) = nil, want error", tt.code)
			} else if err.Field != tt.errField {
				t.Errorf("ValidateISO4217CurrencyCode(%q) error field = %q, want %q", tt.code, err.Field, tt.errField)
			}
		} else {
			if err != nil {
				t.Errorf("ValidateISO4217CurrencyCode(%q) = %v, want nil", tt.code, err)
			}
		}
	}
}
func TestSplitDiagnosisCodes(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"A10.1;B20.2;C30.3", []string{"A10.1", "B20.2", "C30.3"}},
		{"A10.1 ; B20.2 ; C30.3", []string{"A10.1", "B20.2", "C30.3"}},
		{"A10.1;;C30.3", []string{"A10.1", "C30.3"}},
		{" ; ; ", []string{}},
		{"A10.1", []string{"A10.1"}},
		{"", []string{}},
		{"A10.1;B20.2;", []string{"A10.1", "B20.2"}},
		{" ;A10.1; ;B20.2; ", []string{"A10.1", "B20.2"}},
	}

	for _, tt := range tests {
		got := splitDiagnosisCodes(tt.input)
		if len(got) != len(tt.expected) {
			t.Errorf("splitDiagnosisCodes(%q) = %v, want %v", tt.input, got, tt.expected)
			continue
		}
		for i := range got {
			if got[i] != tt.expected[i] {
				t.Errorf("splitDiagnosisCodes(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.expected[i])
			}
		}
	}
}
func TestValidateDiagnosisCodes(t *testing.T) {
	tests := []struct {
		input    string
		wantErr  bool
		errField string
		errMsg   string
	}{
		{"A10.1;B20.2;C30.3", false, "", ""},
		{"A1;B2;C3", false, "", ""},
		{"A10;B20;C30", false, "", ""},
		{"a10.1;b20.2;c30.3", false, "", ""},
		{"", false, "", ""},
		{"A;B;C", false, "", ""},
		{"1A10.1;B20.2", true, "diagnosis_codes", "Each diagnosis code must start with a letter"},
		{"Aabc;B20.2", true, "diagnosis_codes", "Diagnosis code must contain a valid float after the first letter"},
		{"A10.1;2B20.2", true, "diagnosis_codes", "Each diagnosis code must start with a letter"},
		{"Axyz", true, "diagnosis_codes", "Diagnosis code must contain a valid float after the first letter"},
		{"A;", false, "", ""},
		{"A10.1;;C30.3", false, "", ""},
	}

	for _, tt := range tests {
		err := validateDiagnosisCodes(tt.input)
		if tt.wantErr {
			if err == nil {
				t.Errorf("validateDiagnosisCodes(%q) = nil, want error", tt.input)
			} else {
				if err.Field != tt.errField {
					t.Errorf("validateDiagnosisCodes(%q) error field = %q, want %q", tt.input, err.Field, tt.errField)
				}
				if tt.errMsg != "" && err.Message != tt.errMsg {
					t.Errorf("validateDiagnosisCodes(%q) error message = %q, want %q", tt.input, err.Message, tt.errMsg)
				}
			}
		} else {
			if err != nil {
				t.Errorf("validateDiagnosisCodes(%q) = %v, want nil", tt.input, err)
			}
		}
	}
}
func TestClaim_Validate(t *testing.T) {
	validClaim := Claim{
		ID:             "CLM123",
		PatientID:      "PAT456",
		ProviderNPI:    "1234567890",
		ServiceDate:    time.Now(),
		CPTCode:        "A1234",
		DiagnosisCodes: "A10.1;B20.2",
		Amount:         100.0,
		Currency:       "USD",
	}

	tests := []struct {
		name    string
		claim   Claim
		wantErr bool
		field   string
		message string
	}{
		{
			name:    "valid claim",
			claim:   validClaim,
			wantErr: false,
		},
		{
			name:    "missing claim ID",
			claim:   func() Claim { c := validClaim; c.ID = ""; return c }(),
			wantErr: true,
			field:   "",
			message: "Claim ID is required",
		},
		{
			name:    "missing patient ID",
			claim:   func() Claim { c := validClaim; c.PatientID = ""; return c }(),
			wantErr: true,
			field:   "patient_id",
			message: "Patient ID is required",
		},
		{
			name:    "missing provider NPI",
			claim:   func() Claim { c := validClaim; c.ProviderNPI = ""; return c }(),
			wantErr: true,
			field:   "provider_npi",
			message: "Provider NPI is required",
		},
		{
			name:    "invalid provider NPI length",
			claim:   func() Claim { c := validClaim; c.ProviderNPI = "12345"; return c }(),
			wantErr: true,
			field:   "provider_npi",
			message: "Provider NPI must be 10 digits",
		},
		{
			name:    "provider NPI not all digits",
			claim:   func() Claim { c := validClaim; c.ProviderNPI = "12345abcde"; return c }(),
			wantErr: true,
			field:   "provider_npi",
			message: "Provider NPI must be 10 digits",
		},
		{
			name:    "missing service date",
			claim:   func() Claim { c := validClaim; c.ServiceDate = time.Time{}; return c }(),
			wantErr: true,
			field:   "service_date",
			message: "Service date is required",
		},
		{
			name:    "missing CPT code",
			claim:   func() Claim { c := validClaim; c.CPTCode = ""; return c }(),
			wantErr: true,
			field:   "cpt_code",
			message: "CPT code is required",
		},
		{
			name:    "invalid CPT code length",
			claim:   func() Claim { c := validClaim; c.CPTCode = "A123"; return c }(),
			wantErr: true,
			field:   "cpt_code",
			message: "CPT code must be 5 alphanumeric characters",
		},
		{
			name:    "invalid CPT code non-alphanumeric",
			claim:   func() Claim { c := validClaim; c.CPTCode = "A12$4"; return c }(),
			wantErr: true,
			field:   "cpt_code",
			message: "CPT code must be 5 alphanumeric characters",
		},
		{
			name:    "invalid diagnosis codes",
			claim:   func() Claim { c := validClaim; c.DiagnosisCodes = "1A10.1"; return c }(),
			wantErr: true,
			field:   "diagnosis_codes",
			message: "Each diagnosis code must start with a letter",
		},
		{
			name:    "amount zero",
			claim:   func() Claim { c := validClaim; c.Amount = 0; return c }(),
			wantErr: true,
			field:   "amount",
			message: "Amount must be positive",
		},
		{
			name:    "amount negative",
			claim:   func() Claim { c := validClaim; c.Amount = -10; return c }(),
			wantErr: true,
			field:   "amount",
			message: "Amount must be positive",
		},
		{
			name:    "invalid currency code",
			claim:   func() Claim { c := validClaim; c.Currency = "ZZZ"; return c }(),
			wantErr: true,
			field:   "currency",
			message: "Currency code is not a valid ISO 4217 code",
		},
		{
			name:    "empty currency code (allowed)",
			claim:   func() Claim { c := validClaim; c.Currency = ""; return c }(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.claim.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() = nil, want error")
				} else {
					if tt.field != "" && err.Field != tt.field {
						t.Errorf("Validate() error field = %q, want %q", err.Field, tt.field)
					}
					if tt.message != "" && err.Message != tt.message {
						t.Errorf("Validate() error message = %q, want %q", err.Message, tt.message)
					}
				}
			} else {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
			}
		})
	}
}
