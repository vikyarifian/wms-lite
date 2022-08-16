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
func (s *Service) GetWarehouseVisualLayout(warehouseID int) (*WarehouseVisualLayout, error) {
	detail, err := s.repo.GetWarehouseDetail(warehouseID)
	if err != nil {
		return nil, err
	}

	var totalBins int
	var sumPercentage float64
	var racks []RackVisual

	for _, r := range detail.Racks {
		var bins []BinVisual
		for _, b := range r.Bins {
			pct := 0.0
			if b.VolumeMaksM3 > 0 {
				pct = (b.VolumeTerisiM3 / b.VolumeMaksM3) * 100.0
			}

			colorClass := "bg-slate-100 border-slate-300 text-slate-700"
			status := "Kosong"

			if pct > 0 && pct <= 30 {
				colorClass = "bg-green-100 border-green-400 text-green-800"
				status = "Aman"
			} else if pct > 30 && pct <= 75 {
				colorClass = "bg-yellow-100 border-yellow-400 text-yellow-800"
				status = "Medium"
			} else if pct > 75 && pct <= 100 {
				colorClass = "bg-orange-100 border-orange-400 text-orange-800 font-bold"
				status = "Hampir Penuh"
			} else if pct > 100 {
				colorClass = "bg-red-100 border-red-500 text-red-800 animate-pulse font-bold"
				status = "Overload"
			}

			bins = append(bins, BinVisual{
				BinID:          b.ID,
				KodeBin:        b.KodeBin,
				VolumeMaksM3:   b.VolumeMaksM3,
				VolumeTerisiM3: b.VolumeTerisiM3,
				Percentage:     pct,
				ColorClass:     colorClass,
				Status:         status,
			})

			sumPercentage += pct
			totalBins++
		}

		racks = append(racks, RackVisual{
			RackID:  r.ID,
			KodeRak: r.KodeRak,
			Zona:    r.Zona,
			Bins:    bins,
		})
	}

	avgUsage := 0.0
	if totalBins > 0 {
		avgUsage = sumPercentage / float64(totalBins)
	}

	return &WarehouseVisualLayout{
		WarehouseID:  detail.ID,
		Nama:         detail.Nama,
		Lokasi:       detail.Lokasi,
		KapasitasM3:  detail.KapasitasM3,
		TotalRacks:   len(detail.Racks),
		TotalBins:    totalBins,
		AverageUsage: avgUsage,
		Racks:        racks,
	}, nil
}

// GenerateMutasiCSV formats daily stock movements of a specific date to direct CSV byte stream.
