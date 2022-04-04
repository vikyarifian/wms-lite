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

type ReceivingLog struct {
	ID              int
	PurchaseOrderID int
	Operator        string
	ReceivedAt      time.Time
}

type ReceivingItem struct {
	ID             int
	ReceivingLogID int
	ItemID         int
	BinID          int
	QtyReceived    int
	Status         string
}

type TransferRequest struct {
	ID                int
	SourceWarehouseID int
	TargetWarehouseID int
	Status            string
	PIC               string
	RequestedAt       time.Time
}

type TransferItem struct {
	ID                int
	TransferRequestID int
	ItemID            int
	Qty               int
}

type StockOpname struct {
	ID            int
	WarehouseID   int
	PIC           string
	TanggalOpname time.Time
	Status        string
}

type OpnameDetail struct {
	ID            int
	StockOpnameID int
	BinID         int
	ItemID        int
	QtySistem     int
	QtyFisik      int
	Selisih       int
}

type StockMovement struct {
	ID         int
	ItemID     int
	SrcBinID   *int
	DestBinID  *int
	Qty        int
	TipeMutasi string
	Operator   string
	CreatedAt  time.Time
}

// DTO structures for display support

type WarehouseDetail struct {
	Warehouse
	Racks []RackDetail
}

type RackDetail struct {
	Rack
	Bins []Bin
}

type LowStockAlert struct {
	ItemID        int
	SKU           string
	Nama          string
	Kategori      string
	ThresholdStok int
	CurrentStok   int
}

type StockSearchResult struct {
	StockID       int
	SKU           string
	ItemNama      string
	WarehouseNama string
	KodeRak       string
	KodeBin       string
	BatchNo       string
	Qty           int
	Status        string
}

type FIFOPickingSuggestion struct {
	StockID       int
	BinID         int
	KodeBin       string
	KodeRak       string
	WarehouseNama string
	BatchNo       string
	Qty           int
	ReceivedAt    time.Time
}

type TransferRequestDetail struct {
	TransferRequest
	SourceWarehouseName string
	TargetWarehouseName string
	Items               []TransferItemWithDetails
}

type TransferItemWithDetails struct {
	TransferItem
	SKU      string
	ItemNama string
	Unit     string
}

type StockOpnameDetail struct {
	StockOpname
	WarehouseNama string
}

type OpnameDetailWithNames struct {
	OpnameDetail
	KodeBin  string
	SKU      string
	ItemNama string
	Unit     string
}

