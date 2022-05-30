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
