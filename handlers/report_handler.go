package handlers

import (
	"encoding/json"
	"kasir-api-pertemuan3/services"
	"net/http"
	"time"
)

type ReportHandler struct {
	service *services.ReportService
}

func NewReportHandler(service *services.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

// HandleReport menangani endpoint /api/report
func (h *ReportHandler) HandleReport(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetReport(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetReport mendapatkan laporan penjualan
// GET /api/report/hari-ini → laporan hari ini
// GET /api/report?start_date=2026-01-01&end_date=2026-02-01 → laporan range tanggal
func (h *ReportHandler) GetReport(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Cek apakah request ke /api/report/hari-ini
	if len(path) > len("/api/report/") && path[len("/api/report/"):] == "hari-ini" {
		h.getTodayReport(w, r)
		return
	}

	// Cek query parameter untuk range tanggal
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")

	// Jika tidak ada parameter, default ke hari ini
	if startDateStr == "" || endDateStr == "" {
		h.getTodayReport(w, r)
		return
	}

	// Parse tanggal
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		http.Error(w, "Format tanggal mulai salah (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		http.Error(w, "Format tanggal akhir salah (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	summary, err := h.service.GetSalesSummary(startDate, endDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

func (h *ReportHandler) getTodayReport(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetTodaySummary()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
