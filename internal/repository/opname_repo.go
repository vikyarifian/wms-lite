package repository

import (
	"database/sql"
	"time"
)

// GetStockOpnameByID retrieves a specific stock opname record by its unique ID.
func (r *Repository) GetStockOpnameByID(id int) (*StockOpnameDetail, error) {
	query := `
		SELECT s.id, s.warehouse_id, s.pic, s.tanggal_opname, s.status, w.nama
		FROM stock_opnames s
		JOIN warehouses w ON s.warehouse_id = w.id
		WHERE s.id = $1
	`
	var s StockOpnameDetail
	err := r.db.QueryRow(query, id).Scan(
		&s.ID,
		&s.WarehouseID,
		&s.PIC,
		&s.TanggalOpname,
		&s.Status,
		&s.WarehouseNama,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// HasActiveDraftOpname checks if there is already an un-reconciled (draft) opname sheet for a warehouse.
