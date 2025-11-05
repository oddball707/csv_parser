package router

import (
	"encoding/json"
	"net/http"

	"github.com/oddball707/csv_parser/model"
	"github.com/oddball707/csv_parser/service"
)

type Handler struct {
	service service.ClaimService
}

type ParseRequest struct {
	CSVData []byte `json:"csv_data"`
}

func NewHandler(svc service.ClaimService) *Handler {
	return &Handler{
		service: svc,
	}
}

func (h *Handler) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (h *Handler) ImportClaimsHandler(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	if mode != "validate" && mode != "convert" && mode != "process" {
		http.Error(w, "Invalid mode parameter", http.StatusBadRequest)
		return
	}
	//TODO: Handle X-Idempotency-Key header
	_ = r.Header.Get("X-Idempotency-Key")
	strict := r.URL.Query().Get("strict")
	if strict != "" && strict != "true" && strict != "false" {
		http.Error(w, "Invalid strict parameter", http.StatusBadRequest)
		return
	}

	var csvFiles [][]byte

	contentType := r.Header.Get("Content-Type")
	if contentType != "" && contentType[:19] == "multipart/form-data" {
		// Parse multipart form
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
			return
		}
		files := r.MultipartForm.File["files[]"]
		if len(files) == 0 || len(files) > 5 {
			http.Error(w, "Must upload 1 to 5 CSV files", http.StatusBadRequest)
			return
		}
		for _, fh := range files {
			file, err := fh.Open()
			if err != nil {
				http.Error(w, "Failed to open uploaded file", http.StatusBadRequest)
				return
			}
			defer file.Close()
			data := make([]byte, fh.Size)
			_, err = file.Read(data)
			if err != nil {
				http.Error(w, "Failed to read uploaded file", http.StatusBadRequest)
				return
			}
			csvFiles = append(csvFiles, data)
		}
	} else {
		// Handle JSON body
		var req ParseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		if len(req.CSVData) == 0 {
			http.Error(w, "CSV data is required", http.StatusBadRequest)
			return
		}
		csvFiles = append(csvFiles, req.CSVData)
	}

	switch mode {
	case "validate":
		HandleValidateRequest(csvFiles, h, w)
	case "convert":
		HandleConvertRequest(csvFiles, h, w)
	case "process":
		HandleProcessRequest(csvFiles, h, w)
	default:
		http.Error(w, "Unsupported mode", http.StatusBadRequest)
	}
}

func HandleValidateRequest(csvFiles [][]byte, h *Handler, w http.ResponseWriter) {
	var result model.ValidationReport
	for _, data := range csvFiles {
		fileData, errDetails, err := h.service.ParseClaim(data)
		if err != nil {
			http.Error(w, "Failed to parse claims", http.StatusBadRequest)
			return
		}
		fileReport := h.service.ValidateClaims(fileData)
		result.TotalClaims += fileReport.TotalClaims
		result.ValidClaims += fileReport.ValidClaims
		result.InvalidClaims += fileReport.InvalidClaims
		result.Errors = append(result.Errors, errDetails...)
		result.Errors = append(result.Errors, fileReport.Errors...)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func HandleConvertRequest(csvFiles [][]byte, h *Handler, w http.ResponseWriter) {
	// Implementation for convert mode would go here
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	var result model.ConvertReport
	for _, data := range csvFiles {
		fileClaims, errDetails, err := h.service.ParseClaim(data)
		if err != nil {
			http.Error(w, "Failed to parse claims", http.StatusBadRequest)
			return
		}
		fileValidationReport := h.service.ValidateClaims(fileClaims)
		result.TotalClaims += fileValidationReport.TotalClaims
		result.Converted += fileValidationReport.ValidClaims
		result.Failed += fileValidationReport.InvalidClaims
		result.Errors = append(result.Errors, errDetails...)
		result.Errors = append(result.Errors, fileValidationReport.Errors...)
		result.Claims = append(result.Claims, fileClaims...)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func HandleProcessRequest(csvFiles [][]byte, h *Handler, w http.ResponseWriter) {
	// Implementation for Process mode would go here
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	result := model.ProcessReport{
		ByCPTCode:     make(map[string]model.Summary),
		ByProviderNPI: make(map[string]model.Summary),
	}

	for _, data := range csvFiles {
		fileClaims, _, err := h.service.ParseClaim(data)
		if err != nil {
			http.Error(w, "Failed to parse claims", http.StatusBadRequest)
			return
		}
		fileValidationReport := h.service.ValidateClaims(fileClaims)
		processReport, err := h.service.ProcessClaims(fileClaims)
		if err != nil {
			http.Error(w, "Failed to process claims", http.StatusInternalServerError)
			return
		}
		result.TotalClaims += fileValidationReport.TotalClaims
		result.SkippedRows += fileValidationReport.InvalidClaims
		result.TotalAmount += processReport.TotalAmount
		for npi, summary := range processReport.ByProviderNPI {
			if _, exists := result.ByProviderNPI[npi]; !exists {
				result.ByProviderNPI[npi] = model.Summary{}
			}
			existing := result.ByProviderNPI[npi]
			existing.Count += summary.Count
			existing.TotalAmount += summary.TotalAmount
			result.ByProviderNPI[npi] = existing
		}
		for cpt, summary := range processReport.ByCPTCode {
			if _, exists := result.ByCPTCode[cpt]; !exists {
				result.ByCPTCode[cpt] = model.Summary{}
			}
			existing := result.ByCPTCode[cpt]
			existing.Count += summary.Count
			existing.TotalAmount += summary.TotalAmount
			result.ByCPTCode[cpt] = existing
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
