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
