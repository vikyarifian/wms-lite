package repository

import (
	"database/sql"
	"fmt"
	"time"
)

// WarehouseCapacitySummary represents a warehouse summary for the dashboard or reports.
type WarehouseCapacitySummary struct {
	WarehouseID   int
	WarehouseNama string
	TotalRacks    int
	TotalBins     int
	TotalVolume   float64
	UsedVolume    float64
}

// BinLabelData represents detailed bin information for printable layout views.
type BinLabelData struct {
	BinID           int
	KodeBin         string
	KodeRak         string
	Zona            string
	WarehouseNama   string
	WarehouseLokasi string
	VolumeMaksM3    float64
	VolumeTerisiM3  float64
}

// BinInventoryStock represents a detailed stock breakdown inside a specific bin.
type BinInventoryStock struct {
	StockID    int
	ItemID     int
	SKU        string
	Nama       string
	Kategori   string
	Unit       string
	BatchNo    string
	Qty        int
	Status     string
	ReceivedAt time.Time
}

// GetWarehouseCapacitySummaries retrieves operational summaries and capacity for all warehouses.
func (r *Repository) GetWarehouseCapacitySummaries() ([]WarehouseCapacitySummary, error) {
	query := `
		select 
			w.id, 
			w.nama, 
			count(distinct r.id) as total_racks,
			count(distinct b.id) as total_bins,
			coalesce(sum(b.volume_maks_m3), 0) as total_volume,
			coalesce(sum(b.volume_terisi_m3), 0) as used_volume
		from warehouses w
		left join racks r on r.warehouse_id = w.id
		left join bins b on b.rack_id = r.id
		group by w.id, w.nama
		order by w.id
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get warehouse summaries: %v", err)
	}
	defer rows.Close()

	var summaries []WarehouseCapacitySummary
	for rows.Next() {
		var s WarehouseCapacitySummary
		err := rows.Scan(&s.WarehouseID, &s.WarehouseNama, &s.TotalRacks, &s.TotalBins, &s.TotalVolume, &s.UsedVolume)
		if err != nil {
			return nil, fmt.Errorf("failed scanning warehouse summary: %v", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, nil
}

// GetBinLabelData retrieves detail information for a single bin to be printed on tags or labels.
func (r *Repository) GetBinLabelData(binID int) (*BinLabelData, error) {
	query := `
		select 
			b.id, 
			b.kode_bin, 
			r.kode_rak, 
			r.zona, 
			w.nama, 
			w.lokasi,
			b.volume_maks_m3, 
			b.volume_terisi_m3
		from bins b
		join racks r on b.rack_id = r.id
		join warehouses w on r.warehouse_id = w.id
		where b.id = $1
	`
	var data BinLabelData
	err := r.db.QueryRow(query, binID).Scan(
		&data.BinID,
		&data.KodeBin,
		&data.KodeRak,
		&data.Zona,
		&data.WarehouseNama,
		&data.WarehouseLokasi,
		&data.VolumeMaksM3,
		&data.VolumeTerisiM3,
	)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// GetInventoryByBin returns the current inventory item details located inside a physical bin.
