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
func (s *Service) CreateTransferRequest(sourceWH, targetWH int, pic string, items []TransferItemInput) (int, error) {
	if len(items) == 0 {
		return 0, fmt.Errorf("transfer items cannot be empty")
	}

	uow, err := s.repo.Begin()
	if err != nil {
		return 0, err
	}
	defer uow.Rollback()

	req := &repository.TransferRequest{
		SourceWarehouseID: sourceWH,
		TargetWarehouseID: targetWH,
		Status:            "pending",
		PIC:               pic,
		RequestedAt:       time.Now(),
	}

	reqID, err := uow.CreateTransferRequest(req)
	if err != nil {
		return 0, fmt.Errorf("failed to save transfer request header: %v", err)
	}

	for _, item := range items {
		ti := &repository.TransferItem{
			TransferRequestID: reqID,
			ItemID:            item.ItemID,
			Qty:               item.Qty,
		}
		_, err = uow.CreateTransferItem(ti)
		if err != nil {
			return 0, fmt.Errorf("failed to register transfer request row: %v", err)
		}
	}

	if err := uow.Commit(); err != nil {
		return 0, err
	}

	return reqID, nil
}

// ApproveTransferRequest transitions pending request status so it is ready for execution dispatching.
func (s *Service) ApproveTransferRequest(id int) error { 
	return s.repo.WithTx(func(tx *sql.Tx) error {
		return s.repo.UpdateTransferStatus(tx, id, "approved")
	})
}

// CompleteTransferRequest completes transfer and mutates stock location from source to destination warehouses.
func (s *Service) CompleteTransferRequest(id int, operator string, targetBinID int) error {
	tr, err := s.repo.GetTransferRequestByID(id)
	if err != nil {
		return err
	}

	if tr.Status != "approved" {
		return fmt.Errorf("cannot complete transfer request in status: %s", tr.Status)
	}

	bins, err := s.repo.GetBinsByWarehouse(tr.TargetWarehouseID)
	if err != nil {
		return err
	}
	found := false
	for _, b := range bins {
		if b.ID == targetBinID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("target bin %d does not belong to target warehouse %d", targetBinID, tr.TargetWarehouseID)
	}

	return s.repo.WithTx(func(tx *sql.Tx) error {
		for _, item := range tr.Items {
			// Fetch suggestions specifically for the source warehouse to avoid global stock limit/filtering issues
			filtered, err := s.repo.GetFIFOPickingSuggestionsByWarehouseWithTx(tx, item.ItemID, tr.SourceWarehouseName)
			if err != nil {
				return err
			}

			totalAvailable := 0
			for _, f := range filtered {
				totalAvailable += f.Qty
			}

			if totalAvailable < item.Qty {
				return fmt.Errorf("insufficient stock in source '%s' for SKU %s", tr.SourceWarehouseName, item.SKU)
			}

			remaining := item.Qty
			for _, sugg := range filtered { 
				if remaining <= 0 {
					break
				}

				qtyToPick := sugg.Qty
				if qtyToPick > remaining {
					qtyToPick = remaining
				}

				_, srcBinID, batchNo, err := s.repo.DispatchStock(tx, sugg.StockID, qtyToPick)
				if err != nil {
					return err
				}

				err = s.repo.UpdateBinVolume(tx, srcBinID, -float64(qtyToPick)*0.01)
				if err != nil {
					return err
				}

				var targetStockID int
				err = tx.QueryRow(`
					SELECT id FROM inventory_stocks 
					WHERE bin_id = $1 AND item_id = $2 AND batch_no = $3 AND status = $4`,
					targetBinID, item.ItemID, batchNo, sugg.Status).Scan(&targetStockID)

				if err == sql.ErrNoRows {
					_, err = tx.Exec(`
						INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at)
						VALUES ($1, $2, $3, $4, $5, $6)`,
						targetBinID, item.ItemID, batchNo, qtyToPick, sugg.Status, time.Now())
				} else if err == nil {
					_, err = tx.Exec("UPDATE inventory_stocks SET qty = qty + $1 WHERE id = $2", qtyToPick, targetStockID)
				}

				if err != nil {
					return fmt.Errorf("failed to load stock to target: %v", err)
				}

				err = s.repo.UpdateBinVolume(tx, targetBinID, float64(qtyToPick)*0.01)
				if err != nil {
					return err
				}

				localSrcBinID := srcBinID
				localTargetBinID := targetBinID
				sm := &repository.StockMovement{
					ItemID:     item.ItemID,
					SrcBinID:   &localSrcBinID,
					DestBinID:  &localTargetBinID,
					Qty:        qtyToPick,
					TipeMutasi: "MUTASI",
					Operator:   operator,
					CreatedAt:  time.Now(),
				}

				err = s.repo.CreateStockMovement(tx, sm)
				if err != nil {
					return err
				}

				remaining -= qtyToPick
			}
		}

		return s.repo.UpdateTransferStatus(tx, id, "completed")
	})
}

// CreateStockOpname initiates a warehouse stock opname counting audit sheet populate process.
func (s *Service) CreateStockOpname(warehouseID int, pic string) (int, error) {
	exists, err := s.repo.HasActiveDraftOpname(warehouseID)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, fmt.Errorf("an active draft stock opname already exists for this warehouse")
	}

	systemStocks, err := s.repo.GetSystemStocksForWarehouse(warehouseID)
	if err != nil {
		return 0, err
	}

	so := &repository.StockOpname{
		WarehouseID:   warehouseID,
		PIC:           pic,
		TanggalOpname: time.Now(),
		Status:        "draft",
	}

	var soID int
	err = s.repo.WithTx(func(tx *sql.Tx) error {
		id, err := s.repo.CreateStockOpnameWithTx(tx, so)
		if err != nil {
			return err
		}
		soID = id

		for _, ss := range systemStocks {
			detail := &repository.OpnameDetail{
				StockOpnameID: soID,
				BinID:         ss.BinID,
				ItemID:        ss.ItemID,
				QtySistem:     ss.QtySistem,
				QtyFisik:      ss.QtySistem,
				Selisih:       0,
			}
			err = s.repo.CreateOpnameDetailWithTx(tx, detail)
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	return soID, nil
}

// VerifyOpnameDetail logs physical count checks and computes real-time discrepancy parameters.
func (s *Service) VerifyOpnameDetail(detailID int, qtyFisik int) error {
	od, err := s.repo.GetOpnameDetailByID(detailID)
	if err != nil {
		return err
	}

	selisih := qtyFisik - od.QtySistem
	return s.repo.WithTx(func(tx *sql.Tx) error {
		return s.repo.UpdateOpnameDetailByID(tx, detailID, qtyFisik, selisih)
	})
}

// ReconcileStockOpname closes the physical stock opname sheet and creates systemic audit adjustment records.
func (s *Service) ReconcileStockOpname(opnameID int, operator string) error {
	so, err := s.repo.GetStockOpnameByID(opnameID)
	if err != nil {
		return err
	}

	if so.Status != "draft" {
		return fmt.Errorf("cannot reconcile stock opname that is already in status: %s", so.Status)
	}

	details, err := s.repo.GetOpnameDetails(opnameID)
	if err != nil {
		return err
	}

	return s.repo.WithTx(func(tx *sql.Tx) error {
		for _, d := range details {
			if d.Selisih != 0 {
				err = s.repo.UpdateInventoryStockQtyDirectly(tx, d.BinID, d.ItemID, d.QtyFisik)
				if err != nil {
					return fmt.Errorf("failed to update physical stock layouts: %v", err)
				}

				err = s.repo.UpdateBinVolume(tx, d.BinID, float64(d.Selisih)*0.01)
				if err != nil {
					return fmt.Errorf("failed to update bin volume: %v", err)
				}

				tipeMutasi := "OPNAME_ADJUST_UP"
				localBinID := d.BinID
				var srcBin *int = nil
				var destBin *int = &localBinID
				qtyMovement := d.Selisih

				if d.Selisih < 0 {
					tipeMutasi = "OPNAME_ADJUST_DOWN"
					srcBin = &localBinID
					destBin = nil
					qtyMovement = -d.Selisih
				}

				sm := &repository.StockMovement{
					ItemID:     d.ItemID,
					SrcBinID:   srcBin,
					DestBinID:  destBin,
					Qty:        qtyMovement,
					TipeMutasi: tipeMutasi,
					Operator:   operator,
					CreatedAt:  time.Now(),
				}

				err = s.repo.CreateStockMovement(tx, sm)
				if err != nil {
					return fmt.Errorf("failed to create stock movement: %v", err)
				}
			}
		}

		return s.repo.UpdateStockOpnameStatusWithTx(tx, opnameID, "reconciled")
	})
}

// SearchStocks executes HTMX real-time query interface queries.
func (s *Service) SearchStocks(query string) ([]repository.StockSearchResult, error) {
	return s.repo.SearchStocks(query)
}

// GetDailyMutasiReport retrieves movements for daily reporting parameters.
func (s *Service) GetDailyMutasiReport(date time.Time) ([]repository.StockMovementWithDetails, error) {
	return s.repo.GetDailyMutasiReport(date)
}

// GetStockMovements returns complete historical trace records.
func (s *Service) GetStockMovements() ([]repository.StockMovementWithDetails, error) {
	return s.repo.GetStockMovements()
}

// GetLowStockAlerts checks product status against lower threshold guidelines.
func (s *Service) GetLowStockAlerts() ([]repository.LowStockAlert, error) {
	return s.repo.GetLowStockAlerts()
}

// GetStockStatusSummary returns general stock distribution counts.
func (s *Service) GetStockStatusSummary() (map[string]int, error) {
	return s.repo.GetStockStatusSummary()
}

// GetTotalCounts yields high-level general metadata quantities.
func (s *Service) GetTotalCounts() (items int, warehouses int, racks int, bins int, err error) {
	return s.repo.GetTotalCounts()
}

// GetWarehouses maps base operational centers.
func (s *Service) GetWarehouses() ([]repository.Warehouse, error) {
	return s.repo.GetWarehouses()
}

// GetWarehouseCapacitySummaries retrieves layouts for mapping modules.
func (s *Service) GetWarehouseCapacitySummaries() ([]repository.WarehouseCapacitySummary, error) {
	return s.repo.GetWarehouseCapacitySummaries()
}

// GetWarehouseDetail maps individual facility parameters.
func (s *Service) GetWarehouseDetail(id int) (*repository.WarehouseDetail, error) {
	return s.repo.GetWarehouseDetail(id)
}

// GetBinLabelData collects label metrics for physical prints.
func (s *Service) GetBinLabelData(binID int) (*repository.BinLabelData, error) {
	return s.repo.GetBinLabelData(binID)
}

// GetInventoryByBin locates item instances inside a slot.
func (s *Service) GetInventoryByBin(binID int) ([]repository.BinInventoryStock, error) {
	return s.repo.GetInventoryByBin(binID)
}

// GetPurchaseOrders gets lists of inbound expectations.
func (s *Service) GetPurchaseOrders() ([]repository.PurchaseOrder, error) {
	return s.repo.GetPurchaseOrders()
}

// GetPurchaseOrderByID details particular records.
func (s *Service) GetPurchaseOrderByID(id int) (*repository.PurchaseOrder, error) {
	return s.repo.GetPurchaseOrderByID(id)
}

// GetTransferRequests monitors general pending cross transfer actions.
func (s *Service) GetTransferRequests() ([]repository.TransferRequestDetail, error) {
	return s.repo.GetTransferRequests()
}

// GetTransferRequestByID details an individual transfer row.
func (s *Service) GetTransferRequestByID(id int) (*repository.TransferRequestDetail, error) {
	return s.repo.GetTransferRequestByID(id)
}

// GetStockOpnames retrieves stock opname records list.
func (s *Service) GetStockOpnames() ([]repository.StockOpnameDetail, error) {
	return s.repo.GetStockOpnames()
}

// GetOpnameDetails displays verification elements of an ongoing opname.
func (s *Service) GetOpnameDetails(soID int) ([]repository.OpnameDetailWithNames, error) {
	return s.repo.GetOpnameDetails(soID)
}

// GetStockOpnameByID identifies a unique opname check identifier.
func (s *Service) GetStockOpnameByID(id int) (*repository.StockOpnameDetail, error) {
	return s.repo.GetStockOpnameByID(id)
}

// BatchAdjustStockStatus processes status movements across selected stock elements.
func (s *Service) BatchAdjustStockStatus(stockIDs []int, newStatus string, operator string) error {
	return s.repo.BatchAdjustStockStatus(stockIDs, newStatus, operator)
}
