package service

import (
	"database/sql"
	"fmt"
	"time"

	"wms-lite/internal/repository"
)

// Service encapsulates all the business logic for WMS Lite operations.
type Service struct {
	repo *repository.Repository
}

// NewService constructs a new Service instance.
func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

// PickItemSuggestion represents service-level refined recommendation for FIFO picking.
type PickItemSuggestion struct {
	StockID       int       `json="stock_id"`
	BinID         int       `json="bin_id"`
	KodeBin       string    `json="kode_bin"`
	KodeRak       string    `json="kode_rak"`
	WarehouseNama string    `json="warehouse_nama"`
	BatchNo       string    `json="batch_no"`
	QtyToPick     int       `json="qty_to_pick"`
	AvailableQty  int       `json="available_qty"`
	ReceivedAt    time.Time `json="received_at"`
}

// ReceivingItemInput represents item payload from the goods receiving UI.
type ReceivingItemInput struct {
	ItemID      int
	BinID       int
	QtyReceived int
	Status      string
}

// TransferItemInput represents item payload for cross-warehouse transfer initiation.
