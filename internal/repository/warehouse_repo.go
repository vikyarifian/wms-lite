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
