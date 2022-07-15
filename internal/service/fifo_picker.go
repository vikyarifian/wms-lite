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
type TransferItemInput struct {
	ItemID int
	Qty    int
}

// GetFIFOPickingSuggestions calculates and structures the exact inventory quantities to pick in FIFO order.
func (s *Service) GetFIFOPickingSuggestions(itemID int, qtyRequired int) ([]PickItemSuggestion, error) {
	if qtyRequired <= 0 {
		return nil, fmt.Errorf("quantity required must be greater than zero")
	}

	trawSuggestions, err := s.repo.GetFIFOPickingSuggestions(itemID, qtyRequired)
	if err != nil {
		return nil, err
	}

	var suggestions []PickItemSuggestion
	remaining := qtyRequired

	for _, raw := range trawSuggestions {
		if remaining <= 0 {
			break
		}

		qtyToPick := raw.Qty
		if qtyToPick > remaining {
			qtyToPick = remaining
		}

		suggestions = append(suggestions, PickItemSuggestion{
			StockID:       raw.StockID,
			BinID:         raw.BinID,
			KodeBin:       raw.KodeBin,
			KodeRak:       raw.KodeRak,
			WarehouseNama: raw.WarehouseNama,
			BatchNo:       raw.BatchNo,
			QtyToPick:     qtyToPick,
			AvailableQty:  raw.Qty,
			ReceivedAt:    raw.ReceivedAt,
		})

		remaining -= qtyToPick
	}

	return suggestions, nil
}

// DispatchFIFO executes stock reduction across physical locations following the FIFO layout plan.
func (s *Service) DispatchFIFO(itemID int, qtyRequired int, operator string) error {
	if qtyRequired <= 0 {
		return fmt.Errorf("quantity to dispatch must be greater than zero")
	}

	suggestions, err := s.GetFIFOPickingSuggestions(itemID, qtyRequired)
	if err != nil {
		return fmt.Errorf("failed to get picking suggestions: %v", err)
	}

	totalSuggested := 0
	for _, sugg := range suggestions {
		totalSuggested += sugg.QtyToPick
	}

	if totalSuggested < qtyRequired {
		return fmt.Errorf("insufficient available stock: requested %d, but only found %d available", qtyRequired, totalSuggested)
	}

	err = s.repo.WithTx(func(tx *sql.Tx) error {
		for _, sugg := range suggestions {
			pItemID, binID, batchNo, err := s.repo.DispatchStock(tx, sugg.StockID, sugg.QtyToPick)
			if err != nil {
				return fmt.Errorf("dispatch stock failed for stock ID %d: %v", sugg.StockID, err)
			}

			// Estimate a general factor of 0.01 m3 occupied volume decrease per unit dispatched
			volumeDelta := -float64(sugg.QtyToPick) * 0.01
			err = s.repo.UpdateBinVolume(tx, binID, volumeDelta)
			if err != nil {
				return fmt.Errorf("failed to update bin volume: %v", err)
			}

			localBinID := binID
			sm := &repository.StockMovement{
				ItemID:     pItemID,
				SrcBinID:   &localBinID,
				DestBinID:  nil, // Outbound dispatch
				Qty:        sugg.QtyToPick,
				TipeMutasi: "DISPATCH",
				Operator:   operator,
				CreatedAt:  time.Now(),
			}

			err = s.repo.CreateStockMovement(tx, sm)
			if err != nil {
				return fmt.Errorf("failed to log stock movement: %v", err)
			}

			_ = batchNo // maintain layout alignment
		}
		return nil
	})

	return err
}

// ReceiveGoods process inbound materials and maps them into the designated warehouse bin storage.
func (s *Service) ReceiveGoods(poID int, operator string, items []ReceivingItemInput) error {
	if len(items) == 0 {
		return fmt.Errorf("no items to receive")
	}

	return s.repo.WithTx(func(tx *sql.Tx) error {
		logID, err := s.repo.CreateReceivingLog(tx, &repository.ReceivingLog{
			PurchaseOrderID: poID,
			Operator:        operator,
			ReceivedAt:      time.Now(),
		})
		if err != nil {
			return fmt.Errorf("failed to create receiving log: %v", err)
		}

		for _, item := range items {
			_, err = s.repo.CreateReceivingItem(tx, &repository.ReceivingItem{
				ReceivingLogID: logID,
				ItemID:         item.ItemID,
				BinID:          item.BinID,
				QtyReceived:    item.QtyReceived,
				Status:         item.Status,
			})
			if err != nil {
				return fmt.Errorf("failed to save receiving item: %v", err)
			}

			batchNo := fmt.Sprintf("BCH-RCV-%s", time.Now().Format("20060102"))
			var existingID int
			err = tx.QueryRow(`
				SELECT id FROM inventory_stocks 
				WHERE bin_id = $1 AND item_id = $2 AND batch_no = $3 AND status = $4`,
				item.BinID, item.ItemID, batchNo, item.Status).Scan(&existingID)

			if err == sql.ErrNoRows {
				_, err = tx.Exec(`
					INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at)
					VALUES ($1, $2, $3, $4, $5, $6)`,
					item.BinID, item.ItemID, batchNo, item.QtyReceived, item.Status, time.Now())
			} else if err == nil {
				_, err = tx.Exec("UPDATE inventory_stocks SET qty = qty + $1 WHERE id = $2", item.QtyReceived, existingID)
			}

			if err != nil {
				return fmt.Errorf("failed to update stock layout: %v", err)
			}

			volumeDelta := float64(item.QtyReceived) * 0.01
			err = s.repo.UpdateBinVolume(tx, item.BinID, volumeDelta)
			if err != nil {
				return fmt.Errorf("failed to update bin storage volume: %v", err)
			}

			localBinID := item.BinID
			sm := &repository.StockMovement{
				ItemID:     item.ItemID,
				SrcBinID:   nil,
				DestBinID:  &localBinID,
				Qty:        item.QtyReceived,
				TipeMutasi: "RECEIVING",
				Operator:   operator,
				CreatedAt:  time.Now(),
			}
			err = s.repo.CreateStockMovement(tx, sm)
			if err != nil {
				return fmt.Errorf("failed to log stock movement: %v", err)
			}
		}

		err = s.repo.UpdatePOStatus(tx, poID, "completed")
		if err != nil {
			return fmt.Errorf("failed to complete purchase order layout: %v", err)
		}

		return nil
	})
}

// CreateTransferRequest submits an internal warehouse-to-warehouse stock relocation intent utilizing UnitOfWork.
