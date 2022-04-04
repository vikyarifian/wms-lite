package repository

import (
	"database/sql"
	"fmt"
	"time"
)

// Repository handles direct communication with the PostgreSQL database.
type Repository struct {
	db *sql.DB
}

// NewRepository returns a new instance of Repository.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Models definition

type Warehouse struct {
	ID          int
	Nama        string
	Lokasi      string
	KapasitasM3 float64
}

type Rack struct {
	ID          int
	WarehouseID int
	KodeRak     string
	Zona        string
}

type Bin struct {
	ID             int
	RackID         int
	KodeBin        string
	VolumeMaksM3   float64
	VolumeTerisiM3 float64
}

type Item struct {
	ID            int
	SKU           string
	Nama          string
	Kategori      string
	Unit          string
	ThresholdStok int
}

type InventoryStock struct {
	ID         int
	BinID      int
	ItemID     int
	BatchNo    string
	Qty        int
	Status     string
	ReceivedAt time.Time
}

type PurchaseOrder struct {
	ID       int
	PONumber string
	Supplier string
	Status   string
}

