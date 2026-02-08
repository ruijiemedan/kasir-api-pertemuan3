package services

import (
	"fmt"
	"kasir-api-pertemuan3/models"
	"kasir-api-pertemuan3/repositories"
	"time"
)

type ReportService struct {
	repo *repositories.ReportRepository
}

func NewReportService(repo *repositories.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

// GetTodaySummary laporan hari ini
func (s *ReportService) GetTodaySummary() (*models.SalesSummary, error) {
	return s.repo.GetTodaySummary()
}

// GetSalesSummary laporan dengan range tanggal
func (s *ReportService) GetSalesSummary(startDate, endDate time.Time) (*models.SalesSummary, error) {
	// Validasi: end date tidak boleh sebelum start date
	if endDate.Before(startDate) {
		return nil, fmt.Errorf("tanggal akhir tidak boleh sebelum tanggal mulai")
	}
	
	return s.repo.GetSalesSummary(startDate, endDate)
}