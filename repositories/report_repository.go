package repositories

import (
	"database/sql"
	"fmt"
	"kasir-api-pertemuan3/models"
	"time"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

// GetSalesSummary mendapatkan ringkasan penjualan untuk range tanggal tertentu
func (repo *ReportRepository) GetSalesSummary(startDate, endDate time.Time) (*models.SalesSummary, error) {
	// Format tanggal untuk PostgreSQL
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	summary := &models.SalesSummary{
		Periode: fmt.Sprintf("%s s/d %s", startStr, endStr),
	}

	// Query total revenue dan total transaksi
	query := `
		SELECT COALESCE(SUM(total_amount), 0), COUNT(id) 
		FROM transactions 
		WHERE DATE(created_at) BETWEEN $1 AND $2
	`
	err := repo.db.QueryRow(query, startStr, endStr).Scan(&summary.TotalRevenue, &summary.TotalTransaksi)
	if err != nil {
		return nil, err
	}

	// Query produk terlaris
	queryProduk := `
		SELECT p.name, SUM(td.quantity) as total_qty
		FROM transaction_details td
		JOIN products p ON p.id = td.product_id
		JOIN transactions t ON t.id = td.transaction_id
		WHERE DATE(t.created_at) BETWEEN $1 AND $2
		GROUP BY p.id, p.name
		ORDER BY total_qty DESC
		LIMIT 1
	`

	var produkNama string
	var qtyTerjual int
	err = repo.db.QueryRow(queryProduk, startStr, endStr).Scan(&produkNama, &qtyTerjual)
	
	if err == sql.ErrNoRows {
		// Tidak ada transaksi, produk terlaris kosong
		summary.ProdukTerlaris = models.ProdukLaris{
			Nama:       "-",
			QtyTerjual: 0,
		}
	} else if err != nil {
		return nil, err
	} else {
		summary.ProdukTerlaris = models.ProdukLaris{
			Nama:       produkNama,
			QtyTerjual: qtyTerjual,
		}
	}

	return summary, nil
}

// GetTodaySummary mendapatkan ringkasan penjualan hari ini
func (repo *ReportRepository) GetTodaySummary() (*models.SalesSummary, error) {
	today := time.Now()
	return repo.GetSalesSummary(today, today)
}