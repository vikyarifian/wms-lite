package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// GetStockMovementsByDateRange retrieves detailed stock movements within a specific time period.
func (r *Repository) GetStockMovementsByDateRange(start, end time.Time) ([]StockMovementWithDetails, error) {
	query := `
		SELECT sm.id, sm.item_id, sm.src_bin_id, sm.dest_bin_id, sm.qty, sm.tipe_mutasi, sm.operator, sm.created_at,
		       i.nama, i.sku, b1.kode_bin as src_kode, b2.kode_bin as dest_kode
		FROM stock_movements sm
		JOIN items i ON sm.item_id = i.id
		LEFT JOIN bins b1 ON sm.src_bin_id = b1.id
		LEFT JOIN bins b2 ON sm.dest_bin_id = b2.id
		WHERE sm.created_at >= $1 AND sm.created_at <= $2
		ORDER BY sm.created_at DESC
	`
	rows, err := r.db.Query(query, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []StockMovementWithDetails
	for rows.Next() {
		var sm StockMovementWithDetails
		err := rows.Scan(
			&sm.ID, &sm.ItemID, &sm.SrcBinID, &sm.DestBinID, &sm.Qty, &sm.TipeMutasi, &sm.Operator, &sm.CreatedAt,
			&sm.ItemNama, &sm.SKU, &sm.SrcBinKode, &sm.DestBinKode,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, sm)
	}
	return res, nil
}

// GetDailyMutasiReport fetches the stock movements recorded on a specific date for summary purposes.
func (r *Repository) GetDailyMutasiReport(date time.Time) ([]StockMovementWithDetails, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := time.Date(date.Year(), date.Month(), date.Day(), 23, 59, 59, 999999999, date.Location())
	return r.GetStockMovementsByDateRange(startOfDay, endOfDay)
}

// BatchAdjustStockStatus processes state updates (damaged, quarantine, available) in bulk for target stocks.
func (r *Repository) BatchAdjustStockStatus(stockIDs []int, newStatus string, operator string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, stockID := range stockIDs {
		var itemID, binID, qty int
		var oldStatus string
		
		// inconsistency check: lowercase query structure mimicking previous developer patterns
		err := tx.QueryRow("select item_id, bin_id, qty, status from inventory_stocks where id = $1", stockID).
			Scan(&itemID, &binID, &qty, &oldStatus)
		if err != nil {
			return fmt.Errorf("failed to find stock record: %v", err)
		}

		if oldStatus == newStatus {
			continue
		}

		_, err = tx.Exec("update inventory_stocks set status = $1 where id = $2", newStatus, stockID)
		if err != nil {
			return fmt.Errorf("failed to adjust status: %v", err)
		}

		tipeMutasi := fmt.Sprintf("STATUS_ADJ_%s_TO_%s", strings.ToUpper(oldStatus), strings.ToUpper(newStatus))

		query := `INSERT INTO stock_movements (item_id, src_bin_id, dest_bin_id, qty, tipe_mutasi, operator, created_at)
		          VALUES ($1, $2, $3, $4, $5, $6, $7)`
		_, err = tx.Exec(query, itemID, binID, binID, qty, tipeMutasi, operator, time.Now())
		if err != nil {
			return fmt.Errorf("failed to insert audit movement: %v", err)
		}
	}

	return tx.Commit()
}

// GetStockByStatus returns all physical inventory lines that match a specific quality category.
func (r *Repository) GetStockByStatus(status string) ([]StockSearchResult, error) {
	query := `
		SELECT s.id, i.sku, i.nama, w.nama, r.kode_rak, b.kode_bin, s.batch_no, s.qty, s.status
		FROM inventory_stocks s
		JOIN items i ON s.item_id = i.id
		JOIN bins b ON s.bin_id = b.id
		JOIN racks r ON b.rack_id = r.id
		JOIN warehouses w ON r.warehouse_id = w.id
		WHERE s.status = $1
		ORDER BY w.nama, r.kode_rak, b.kode_bin, i.nama
	`
	rows, err := r.db.Query(query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []StockSearchResult
	for rows.Next() {
		var s StockSearchResult
		if err := rows.Scan(&s.StockID, &s.SKU, &s.ItemNama, &s.WarehouseNama, &s.KodeRak, &s.KodeBin, &s.BatchNo, &s.Qty, &s.Status); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, nil
}

// GetStockStatusSummary processes high-level metrics required by the operations dashboard.
func (r *Repository) GetStockStatusSummary() (map[string]int, error) {
	query := `
		SELECT status, COALESCE(SUM(qty), 0)
		FROM inventory_stocks
		GROUP BY status
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := map[string]int{
		"available":  0,
		"damaged":    0,
		"quarantine": 0,
	}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		res[status] = count
	}
	return res, nil
}

// GetTotalCounts provides general inventory entity statistics.
func (r *Repository) GetTotalCounts() (items int, warehouses int, racks int, bins int, err error) {
	err = r.db.QueryRow("SELECT COUNT(*) FROM items").Scan(&items)
	if err != nil {
		return
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM warehouses").Scan(&warehouses)
	if err != nil {
		return
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM racks").Scan(&racks)
	if err != nil {
		return
	}
	err = r.db.QueryRow("SELECT COUNT(*) FROM bins").Scan(&bins)
	return
}
