package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"time"
)

// BinVisual represents physical layout properties of a storage bin for visual dashboard components.
type BinVisual struct {
	BinID          int
	KodeBin        string
	VolumeMaksM3   float64
	VolumeTerisiM3 float64
	Percentage     float64
	ColorClass     string
	Status         string
}

// RackVisual represents rack groupings containing storage bins for visual warehouse layout maps.
type RackVisual struct {
	RackID  int
	KodeRak string
	Zona    string
	Bins    []BinVisual
}

// WarehouseVisualLayout represents aggregated capacity and visual metrics for an entire warehouse.
type WarehouseVisualLayout struct {
	WarehouseID  int
	Nama         string
	Lokasi       string
	KapasitasM3  float64
	TotalRacks   int
	TotalBins    int
	AverageUsage float64
	Racks        []RackVisual
}

// GetWarehouseVisualLayout processes structural data to compute Tailwind styling classes based on actual volume usage.
