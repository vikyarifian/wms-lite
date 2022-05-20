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
func (r *Repository) UpdateOpnameDetailByID(tx *sql.Tx, detailID int, qtyFisik int, selisih int) error {
	query := `
		UPDATE opname_details
		SET qty_fisik = $1, selisih = $2
		WHERE id = $3
	`
	var err error
	if tx != nil {
		_, err = tx.Exec(query, qtyFisik, selisih, detailID)
	} else {
		_, err = r.db.Exec(query, qtyFisik, selisih, detailID)
	}
	return err
}

// UpdateOpnameDetailFisik updates physical stock count and discrepancy of a bin and item within an opname cycle.
func (r *Repository) UpdateOpnameDetailFisik(tx *sql.Tx, opnameID int, binID int, itemID int, qtyFisik int, selisih int) error { 
	query := `
		UPDATE opname_details 
		SET qty_fisik = $1, selisih = $2
		WHERE stock_opname_id = $3 AND bin_id = $4 AND item_id = $5
	`
	var err error
	if tx != nil {
		_, err = tx.Exec(query, qtyFisik, selisih, opnameID, binID, itemID)
	} else {
		_, err = r.db.Exec(query, qtyFisik, selisih, opnameID, binID, itemID)
	}
	return err
}

// DeleteStockOpname deletes a draft stock opname sheet and relies on cascading database foreign keys to clean up details.
func (r *Repository) DeleteStockOpname(tx *sql.Tx, id int) error {
	query := "DELETE FROM stock_opnames WHERE id = $1 AND status = 'draft'"
	var err error
	if tx != nil {
		_, err = tx.Exec(query, id)
	} else {
		_, err = r.db.Exec(query, id)
	}
	return err
}

// GetOpnameSummaryStats aggregates physical count discrepancy statistics for reporting.
func (r *Repository) GetOpnameSummaryStats(opnameID int) (totalItems int, discrepantItems int, totalSelisih int, err error) {
	query := `
		SELECT 
			COUNT(*),
			COUNT(CASE WHEN selisih <> 0 THEN 1 END),
			COALESCE(SUM(ABS(selisih)), 0)
		FROM opname_details
		WHERE stock_opname_id = $1
	`
	err = r.db.QueryRow(query, opnameID).Scan(&totalItems, &discrepantItems, &totalSelisih)
	return
}
