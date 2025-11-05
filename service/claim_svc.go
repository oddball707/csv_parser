package service

import (
	"bytes"
	"encoding/csv"
	"log"
	"strconv"
	"time"

	m "github.com/oddball707/csv_parser/model"
)

var ValidHeader = []string{"claim_id", "patient_id", "provider_npi", "service_date", "cpt_code", "diagnosis_codes", "amount", "currency"}

type Service struct {
	Name string
	// data layer dependency injection would go here
}

type ClaimService interface {
	ParseClaim(data []byte) ([]*m.Claim, []*m.ErrorDetail, error)
	ValidateClaims(claims []*m.Claim) *m.ValidationReport
	ProcessClaims(claims []*m.Claim) (*m.ProcessReport, error)
}

func NewClaimService() *Service {
	return &Service{
		Name: "ClaimService",
	}
}

func (s *Service) ValidateClaims(claims []*m.Claim) *m.ValidationReport {
	report := &m.ValidationReport{}
	for _, claim := range claims {
		report.TotalClaims++
		result := claim.Validate()
		if result != nil {
			report.InvalidClaims++
			report.Errors = append(report.Errors, result)
		} else {
			report.ValidClaims++
		}
	}
	return report
}

func (s *Service) ParseClaim(data []byte) ([]*m.Claim, []*m.ErrorDetail, error) {

	reader := csv.NewReader(bytes.NewReader(data))
	header, err := reader.Read()
	if err != nil {
		log.Print("Error reading csv header: " + err.Error())
		return nil, []*m.ErrorDetail{}, err
	}
	if !isHeaderValid(header) {
		log.Print("Invalid CSV header")
		return nil, []*m.ErrorDetail{}, err
	}

	lines, err := reader.ReadAll()
	if err != nil {
		log.Print("Error Reading Csv: " + err.Error())
		return nil, []*m.ErrorDetail{}, err
	}

	var claims []*m.Claim
	errors := []*m.ErrorDetail{}
	for _, record := range lines {
		claim, errDetail := newClaimFromCSV(record)
		if errDetail != nil {
			log.Print("Error converting CSV record to Claim: " + errDetail.Message)
			errors = append(errors, errDetail)
			continue
		}
		claims = append(claims, claim)
	}
	return claims, errors, nil
}

func (s *Service) ProcessClaims(claims []*m.Claim) (*m.ProcessReport, error) {
	report := &m.ProcessReport{
		ByCPTCode:     make(map[string]m.Summary),
		ByProviderNPI: make(map[string]m.Summary),
	}
	for _, claim := range claims {
		summary, exists := report.ByCPTCode[claim.CPTCode]
		if !exists {
			report.ByCPTCode[claim.CPTCode] = m.Summary{
				Count:       1,
				TotalAmount: claim.Amount,
			}
		} else {
			summary.TotalAmount += claim.Amount
			summary.Count++
		}

		summary, exists = report.ByProviderNPI[claim.ProviderNPI]
		if !exists {
			report.ByProviderNPI[claim.ProviderNPI] = m.Summary{
				Count:       1,
				TotalAmount: claim.Amount,
			}
		} else {
			summary.TotalAmount += claim.Amount
			summary.Count++
		}

		report.TotalAmount += claim.Amount
		report.TotalClaims++
	}
	return report, nil
}

func newClaimFromCSV(record []string) (*m.Claim, *m.ErrorDetail) {
	serviceDate, err := time.Parse("2006-01-02", record[3])
	if err != nil {
		return nil, &m.ErrorDetail{
			Field:   "service_date",
			Message: "Invalid date format, expected YYYY-MM-DD",
		}
	}
	amount, err := strconv.ParseFloat(record[6], 64)
	if err != nil {
		return nil, &m.ErrorDetail{
			Field:   "amount",
			Message: "Invalid amount format",
		}
	}
	return &m.Claim{
		ID:             record[0],
		PatientID:      record[1],
		ProviderNPI:    record[2],
		ServiceDate:    serviceDate,
		CPTCode:        record[4],
		DiagnosisCodes: record[5],
		Amount:         amount,
		Currency:       record[7],
	}, nil
}

func isHeaderValid(header []string) bool {
	if len(header) != len(ValidHeader) {
		return false
	}

	for i, v := range header {
		if v != ValidHeader[i] {
			return false
		}
	}

	return true
}
