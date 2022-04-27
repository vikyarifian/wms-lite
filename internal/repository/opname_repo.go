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
func (r *Repository) HasActiveDraftOpname(warehouseID int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM stock_opnames WHERE warehouse_id = $1 AND status = 'draft')`
	var exists bool
	err := r.db.QueryRow(query, warehouseID).Scan(&exists)
	return exists, err
}

// GetActiveDraftOpnameByWarehouse returns the draft stock opname sheet for the given warehouse, if any.
func (r *Repository) GetActiveDraftOpnameByWarehouse(warehouseID int) (*StockOpname, error) {
	query := `
		SELECT id, warehouse_id, pic, tanggal_opname, status 
		FROM stock_opnames 
		WHERE warehouse_id = $1 AND status = 'draft'
		LIMIT 1
	`
	var s StockOpname
	err := r.db.QueryRow(query, warehouseID).Scan(&s.ID, &s.WarehouseID, &s.PIC, &s.TanggalOpname, &s.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetOpnameDetailByID retrieves a single detail line from an opname cycle.
func (r *Repository) GetOpnameDetailByID(detailID int) (*OpnameDetail, error) {
	query := `
		SELECT id, stock_opname_id, bin_id, item_id, qty_sistem, qty_fisik, selisih
		FROM opname_details
		WHERE id = $1
	`
	var od OpnameDetail
	err := r.db.QueryRow(query, detailID).Scan(
		&od.ID,
		&od.StockOpnameID,
		&od.BinID,
		&od.ItemID,
		&od.QtySistem,
		&od.QtyFisik,
		&od.Selisih,
	)
	if err != nil {
		return nil, err
	}
	return &od, nil
}

// UpdateOpnameDetailByID updates physical stock count and discrepancy of a specific detail item within a transaction.
