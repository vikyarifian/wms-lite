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

type StockMovementWithDetails struct {
	StockMovement
	ItemNama    string
	SKU         string
	SrcBinKode  *string
	DestBinKode *string
}

type SystemStockForOpname struct {
	BinID     int
	ItemID    int
	QtySistem int
}

// --- Unit of Work Abstraction (Over-engineered Transaction Wrapper) ---

type UnitOfWork struct {
	tx *sql.Tx
}

func (r *Repository) Begin() (*UnitOfWork, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	return &UnitOfWork{tx: tx}, nil
}

func (u *UnitOfWork) Commit() error {
	return u.tx.Commit()
}

func (u *UnitOfWork) Rollback() error {
	return u.tx.Rollback()
}

func (u *UnitOfWork) CreateTransferRequest(req *TransferRequest) (int, error) {
	var id int
	query := `INSERT INTO transfer_requests (source_warehouse_id, target_warehouse_id, status, pic, requested_at)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := u.tx.QueryRow(query, req.SourceWarehouseID, req.TargetWarehouseID, req.Status, req.PIC, req.RequestedAt).Scan(&id)
	return id, err
}

func (u *UnitOfWork) CreateTransferItem(item *TransferItem) (int, error) {
	var id int
	query := "INSERT INTO transfer_items (transfer_request_id, item_id, qty) VALUES ($1, $2, $3) RETURNING id"
	err := u.tx.QueryRow(query, item.TransferRequestID, item.ItemID, item.Qty).Scan(&id)
	return id, err
}

func (u *UnitOfWork) InsertStockMovement(sm *StockMovement) error {
	query := `INSERT INTO stock_movements (item_id, src_bin_id, dest_bin_id, qty, tipe_mutasi, operator, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	return u.tx.QueryRow(query, sm.ItemID, sm.SrcBinID, sm.DestBinID, sm.Qty, sm.TipeMutasi, sm.Operator, sm.CreatedAt).Scan(&sm.ID)
}

func (u *UnitOfWork) UpsertInventoryStock(stock *InventoryStock) error {
	var id int
	err := u.tx.QueryRow(`
		SELECT id FROM inventory_stocks 
		WHERE bin_id = $1 AND item_id = $2 AND batch_no = $3 AND status = $4`,
		stock.BinID, stock.ItemID, stock.BatchNo, stock.Status).Scan(&id)

	if err == sql.ErrNoRows {
		query := `INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) 
		          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
		return u.tx.QueryRow(query, stock.BinID, stock.ItemID, stock.BatchNo, stock.Qty, stock.Status, stock.ReceivedAt).Scan(&stock.ID)
	} else if err != nil {
		return err
	}

	_, err = u.tx.Exec("UPDATE inventory_stocks SET qty = qty + $1 WHERE id = $2", stock.Qty, id)
	stock.ID = id
	return err
}

// --- Core Repository Implementations ---

func (r *Repository) WithTx(fn func(*sql.Tx) error) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) GetWarehouses() ([]Warehouse, error) {
	rows, err := r.db.Query("SELECT id, nama, lokasi, kapasitas_m3 FROM warehouses ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Warehouse
	for rows.Next() {
		var w Warehouse
		if err := rows.Scan(&w.ID, &w.Nama, &w.Lokasi, &w.KapasitasM3); err != nil {
			return nil, err
		}
		res = append(res, w)
	}
	return res, nil
}

func (r *Repository) GetWarehouseDetail(id int) (*WarehouseDetail, error) {
	var w WarehouseDetail
	err := r.db.QueryRow("SELECT id, nama, lokasi, kapasitas_m3 FROM warehouses WHERE id = $1", id).
		Scan(&w.ID, &w.Nama, &w.Lokasi, &w.KapasitasM3)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query("SELECT id, warehouse_id, kode_rak, zona FROM racks WHERE warehouse_id = $1 ORDER BY kode_rak", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var rd RackDetail
		err := rows.Scan(&rd.ID, &rd.WarehouseID, &rd.KodeRak, &rd.Zona)
		if err != nil {
			return nil, err
		}
		w.Racks = append(w.Racks, rd)
	}

	for i := range w.Racks {
		binRows, err := r.db.Query("SELECT id, rack_id, kode_bin, volume_maks_m3, volume_terisi_m3 FROM bins WHERE rack_id = $1 ORDER BY kode_bin", w.Racks[i].ID)
		if err != nil {
			return nil, err
		}

		for binRows.Next() {
			var b Bin
			err := binRows.Scan(&b.ID, &b.RackID, &b.KodeBin, &b.VolumeMaksM3, &b.VolumeTerisiM3)
			if err != nil {
				binRows.Close()
				return nil, err
			}
			w.Racks[i].Bins = append(w.Racks[i].Bins, b)
		}
		binRows.Close()
	}

	return &w, nil
}

func (r *Repository) GetBinsByWarehouse(warehouseID int) ([]Bin, error) {
	query := `
		SELECT b.id, b.rack_id, b.kode_bin, b.volume_maks_m3, b.volume_terisi_m3
		FROM bins b
		JOIN racks r ON b.rack_id = r.id
		WHERE r.warehouse_id = $1
		ORDER BY b.kode_bin
	`
	rows, err := r.db.Query(query, warehouseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bins []Bin
	for rows.Next() {
		var b Bin
		if err := rows.Scan(&b.ID, &b.RackID, &b.KodeBin, &b.VolumeMaksM3, &b.VolumeTerisiM3); err != nil {
			return nil, err
		}
		bins = append(bins, b)
	}
	return bins, nil
}

func (r *Repository) GetBinByID(id int) (*Bin, error) {
	var b Bin
	err := r.db.QueryRow("SELECT id, rack_id, kode_bin, volume_maks_m3, volume_terisi_m3 FROM bins WHERE id = $1", id).
		Scan(&b.ID, &b.RackID, &b.KodeBin, &b.VolumeMaksM3, &b.VolumeTerisiM3)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *Repository) UpdateBinVolume(tx *sql.Tx, binID int, deltaVolume float64) error {
	_, err := tx.Exec("UPDATE bins SET volume_terisi_m3 = volume_terisi_m3 + $1 WHERE id = $2", deltaVolume, binID)
	return err
}

func (r *Repository) GetItems() ([]Item, error) {
	rows, err := r.db.Query("SELECT id, sku, nama, kategori, unit, threshold_stok FROM items ORDER BY sku")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Item
	for rows.Next() {
		var i Item
		if err := rows.Scan(&i.ID, &i.SKU, &i.Nama, &i.Kategori, &i.Unit, &i.ThresholdStok); err != nil {
			return nil, err
		}
		res = append(res, i)
	}
	return res, nil
}

func (r *Repository) GetItemByID(id int) (*Item, error) {
	var i Item
	err := r.db.QueryRow("SELECT id, sku, nama, kategori, unit, threshold_stok FROM items WHERE id = $1", id).
		Scan(&i.ID, &i.SKU, &i.Nama, &i.Kategori, &i.Unit, &i.ThresholdStok)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *Repository) GetItemBySKU(sku string) (*Item, error) {
	var i Item
	err := r.db.QueryRow("SELECT id, sku, nama, kategori, unit, threshold_stok FROM items WHERE sku = $1", sku).
		Scan(&i.ID, &i.SKU, &i.Nama, &i.Kategori, &i.Unit, &i.ThresholdStok)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *Repository) SearchItems(searchQuery string) ([]Item, error) {
	query := "SELECT id, sku, nama, kategori, unit, threshold_stok FROM items WHERE sku ILIKE $1 OR nama ILIKE $1 OR kategori ILIKE $1 ORDER BY sku"
	rows, err := r.db.Query(query, "%"+searchQuery+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Item
	for rows.Next() {
		var i Item
		if err := rows.Scan(&i.ID, &i.SKU, &i.Nama, &i.Kategori, &i.Unit, &i.ThresholdStok); err != nil {
			return nil, err
		}
		res = append(res, i)
	}
	return res, nil
}

func (r *Repository) GetLowStockAlerts() ([]LowStockAlert, error) {
	query := `
		SELECT i.id, i.sku, i.nama, i.kategori, i.threshold_stok, COALESCE(SUM(s.qty), 0) as current_stok
		FROM items i
		LEFT JOIN inventory_stocks s ON i.id = s.item_id AND s.status = 'available'
		GROUP BY i.id, i.sku, i.nama, i.kategori, i.threshold_stok
		HAVING COALESCE(SUM(s.qty), 0) < i.threshold_stok
		ORDER BY i.nama
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []LowStockAlert
	for rows.Next() {
		var a LowStockAlert
		if err := rows.Scan(&a.ItemID, &a.SKU, &a.Nama, &a.Kategori, &a.ThresholdStok, &a.CurrentStok); err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (r *Repository) SearchStocks(searchQuery string) ([]StockSearchResult, error) {
	query := `
		SELECT s.id, i.sku, i.nama, w.nama, r.kode_rak, b.kode_bin, s.batch_no, s.qty, s.status
		FROM inventory_stocks s
		JOIN items i ON s.item_id = i.id
		JOIN bins b ON s.bin_id = b.id
		JOIN racks r ON b.rack_id = r.id
		JOIN warehouses w ON r.warehouse_id = w.id
		WHERE i.sku ILIKE $1 OR i.nama ILIKE $1 OR s.batch_no ILIKE $1 OR w.nama ILIKE $1
		ORDER BY w.nama, r.kode_rak, b.kode_bin, i.nama
	`
	rows, err := r.db.Query(query, "%"+searchQuery+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []StockSearchResult
	for rows.Next() {
		var s StockSearchResult
		if err := rows.Scan(&s.StockID, &s.SKU, &s.ItemNama, &s.WarehouseNama, &s.KodeRak, &s.KodeBin, &s.BatchNo, &s.Qty, &s.Status); err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, nil
}

func (r *Repository) GetFIFOPickingSuggestions(itemID int, qtyRequired int) ([]FIFOPickingSuggestion, error) {
	query := `
		SELECT s.id, b.id, b.kode_bin, r.kode_rak, w.nama, s.batch_no, s.qty, s.received_at
		FROM inventory_stocks s
		JOIN bins b ON s.bin_id = b.id
		JOIN racks r ON b.rack_id = r.id
		JOIN warehouses w ON r.warehouse_id = w.id
		WHERE s.item_id = $1 AND s.status = 'available' AND s.qty > 0
		ORDER BY s.received_at ASC, s.qty DESC
	`
	rows, err := r.db.Query(query, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []FIFOPickingSuggestion
	remaining := qtyRequired
	for rows.Next() {
		if remaining <= 0 {
			break
		}
		var s FIFOPickingSuggestion
		if err := rows.Scan(&s.StockID, &s.BinID, &s.KodeBin, &s.KodeRak, &s.WarehouseNama, &s.BatchNo, &s.Qty, &s.ReceivedAt); err != nil {
			return nil, err
		}
		suggestions = append(suggestions, s)
		remaining -= s.Qty
	}
	return suggestions, nil
}

func (r *Repository) GetFIFOPickingSuggestionsByWarehouse(itemID int, warehouseName string) ([]FIFOPickingSuggestion, error) {
	query := `
		SELECT s.id, b.id, b.kode_bin, r.kode_rak, w.nama, s.batch_no, s.qty, s.received_at
		FROM inventory_stocks s
		JOIN bins b ON s.bin_id = b.id
		JOIN racks r ON b.rack_id = r.id
		JOIN warehouses w ON r.warehouse_id = w.id
		WHERE s.item_id = $1 AND s.status = 'available' AND s.qty > 0 AND w.nama = $2
		ORDER BY s.received_at ASC, s.qty DESC
	`
	rows, err := r.db.Query(query, itemID, warehouseName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []FIFOPickingSuggestion
	for rows.Next() {
		var s FIFOPickingSuggestion
		if err := rows.Scan(&s.StockID, &s.BinID, &s.KodeBin, &s.KodeRak, &s.WarehouseNama, &s.BatchNo, &s.Qty, &s.ReceivedAt); err != nil {
			return nil, err
		}
		suggestions = append(suggestions, s)
	}
	return suggestions, nil
}

func (r *Repository) DispatchStock(tx *sql.Tx, stockID int, qtyToPick int) (int, int, string, error) {
	var itemID, binID, qtyVal int
	var batchNo string
	err := tx.QueryRow("SELECT item_id, bin_id, qty, batch_no FROM inventory_stocks WHERE id = $1", stockID).
		Scan(&itemID, &binID, &qtyVal, &batchNo)
	if err != nil {
		return 0, 0, "", err
	}

	if qtyVal < qtyToPick {
		return 0, 0, "", fmt.Errorf("insufficient stock: requested %d, available %d", qtyToPick, qtyVal)
	}

	if qtyVal == qtyToPick {
		_, err = tx.Exec("DELETE FROM inventory_stocks WHERE id = $1", stockID)
	} else {
		_, err = tx.Exec("UPDATE inventory_stocks SET qty = qty - $1 WHERE id = $2", qtyToPick, stockID)
	}
	if err != nil {
		return 0, 0, "", err
	}

	return itemID, binID, batchNo, nil
}

func (r *Repository) GetPurchaseOrders() ([]PurchaseOrder, error) {
	rows, err := r.db.Query("SELECT id, po_number, supplier, status FROM purchase_orders ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []PurchaseOrder
	for rows.Next() {
		var po PurchaseOrder
		if err := rows.Scan(&po.ID, &po.PONumber, &po.Supplier, &po.Status); err != nil {
			return nil, err
		}
		res = append(res, po)
	}
	return res, nil
}

func (r *Repository) GetPurchaseOrderByID(id int) (*PurchaseOrder, error) {
	var po PurchaseOrder
	err := r.db.QueryRow("SELECT id, po_number, supplier, status FROM purchase_orders WHERE id = $1", id).
		Scan(&po.ID, &po.PONumber, &po.Supplier, &po.Status)
	if err != nil {
		return nil, err
	}
	return &po, nil
}

func (r *Repository) CreateReceivingLog(tx *sql.Tx, log *ReceivingLog) (int, error) {
	var id int
	query := "INSERT INTO receiving_logs (purchase_order_id, operator, received_at) VALUES ($1, $2, $3) RETURNING id"
	err := tx.QueryRow(query, log.PurchaseOrderID, log.Operator, log.ReceivedAt).Scan(&id)
	return id, err
}

func (r *Repository) CreateReceivingItem(tx *sql.Tx, item *ReceivingItem) (int, error) {
	var id int
	query := "INSERT INTO receiving_items (receiving_log_id, item_id, bin_id, qty_received, status) VALUES ($1, $2, $3, $4, $5) RETURNING id"
	err := tx.QueryRow(query, item.ReceivingLogID, item.ItemID, item.BinID, item.QtyReceived, item.Status).Scan(&id)
	return id, err
}

func (r *Repository) UpdatePOStatus(tx *sql.Tx, poID int, status string) error {
	_, err := tx.Exec("UPDATE purchase_orders SET status = $1 WHERE id = $2", status, poID)
	return err
}

func (r *Repository) GetStockByID(id int) (*InventoryStock, error) {
	var s InventoryStock
	err := r.db.QueryRow("SELECT id, bin_id, item_id, batch_no, qty, status, received_at FROM inventory_stocks WHERE id = $1", id).
		Scan(&s.ID, &s.BinID, &s.ItemID, &s.BatchNo, &s.Qty, &s.Status, &s.ReceivedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) AdjustStockStatus(tx *sql.Tx, stockID int, newStatus string) error {
	_, err := tx.Exec("UPDATE inventory_stocks SET status = $1 WHERE id = $2", newStatus, stockID)
	return err
}

func (r *Repository) GetTransferRequests() ([]TransferRequestDetail, error) {
	query := `
		SELECT t.id, t.source_warehouse_id, t.target_warehouse_id, t.status, t.pic, t.requested_at,
		       w1.nama as src_nama, w2.nama as dest_nama
		FROM transfer_requests t
		JOIN warehouses w1 ON t.source_warehouse_id = w1.id
		JOIN warehouses w2 ON t.target_warehouse_id = w2.id
		ORDER BY t.requested_at DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []TransferRequestDetail
	for rows.Next() {
		var tr TransferRequestDetail
		err := rows.Scan(
			&tr.ID, &tr.SourceWarehouseID, &tr.TargetWarehouseID, &tr.Status, &tr.PIC, &tr.RequestedAt,
			&tr.SourceWarehouseName, &tr.TargetWarehouseName,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, tr)
	}
	return res, nil
}

func (r *Repository) GetTransferRequestByID(id int) (*TransferRequestDetail, error) {
	query := `
		SELECT t.id, t.source_warehouse_id, t.target_warehouse_id, t.status, t.pic, t.requested_at,
		       w1.nama as src_nama, w2.nama as dest_nama
		FROM transfer_requests t
		JOIN warehouses w1 ON t.source_warehouse_id = w1.id
		JOIN warehouses w2 ON t.target_warehouse_id = w2.id
		WHERE t.id = $1
	`
	var tr TransferRequestDetail
	err := r.db.QueryRow(query, id).Scan(
		&tr.ID, &tr.SourceWarehouseID, &tr.TargetWarehouseID, &tr.Status, &tr.PIC, &tr.RequestedAt,
		&tr.SourceWarehouseName, &tr.TargetWarehouseName,
	)
	if err != nil {
		return nil, err
	}

	itemQuery := `
		SELECT ti.id, ti.transfer_request_id, ti.item_id, ti.qty, i.sku, i.nama, i.unit
		FROM transfer_items ti
		JOIN items i ON ti.item_id = i.id
		WHERE ti.transfer_request_id = $1
	`
	rows, err := r.db.Query(itemQuery, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ti TransferItemWithDetails
		if err := rows.Scan(&ti.ID, &ti.TransferRequestID, &ti.ItemID, &ti.Qty, &ti.SKU, &ti.ItemNama, &ti.Unit); err != nil {
			return nil, err
		}
		tr.Items = append(tr.Items, ti)
	}

	return &tr, nil
}

func (r *Repository) UpdateTransferStatus(tx *sql.Tx, id int, status string) error {
	_, err := tx.Exec("UPDATE transfer_requests SET status = $1 WHERE id = $2", status, id)
	return err
}

func (r *Repository) CreateStockOpname(so *StockOpname) (int, error) {
	var id int
	query := "INSERT INTO stock_opnames (warehouse_id, pic, tanggal_opname, status) VALUES ($1, $2, $3, $4) RETURNING id"
	err := r.db.QueryRow(query, so.WarehouseID, so.PIC, so.TanggalOpname, so.Status).Scan(&id)
	return id, err
}

func (r *Repository) CreateStockOpnameWithTx(tx *sql.Tx, so *StockOpname) (int, error) {
	var id int
	query := "INSERT INTO stock_opnames (warehouse_id, pic, tanggal_opname, status) VALUES ($1, $2, $3, $4) RETURNING id"
	err := tx.QueryRow(query, so.WarehouseID, so.PIC, so.TanggalOpname, so.Status).Scan(&id)
	return id, err
}

func (r *Repository) CreateOpnameDetail(det *OpnameDetail) error {
	query := "INSERT INTO opname_details (stock_opname_id, bin_id, item_id, qty_sistem, qty_fisik, selisih) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := r.db.Exec(query, det.StockOpnameID, det.BinID, det.ItemID, det.QtySistem, det.QtyFisik, det.Selisih)
	return err
}

func (r *Repository) CreateOpnameDetailWithTx(tx *sql.Tx, det *OpnameDetail) error {
	query := "INSERT INTO opname_details (stock_opname_id, bin_id, item_id, qty_sistem, qty_fisik, selisih) VALUES ($1, $2, $3, $4, $5, $6)"
	_, err := tx.Exec(query, det.StockOpnameID, det.BinID, det.ItemID, det.QtySistem, det.QtyFisik, det.Selisih)
	return err
}

func (r *Repository) GetStockOpnames() ([]StockOpnameDetail, error) {
	query := `
		SELECT s.id, s.warehouse_id, s.pic, s.tanggal_opname, s.status, w.nama
		FROM stock_opnames s
		JOIN warehouses w ON s.warehouse_id = w.id
		ORDER BY s.tanggal_opname DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []StockOpnameDetail
	for rows.Next() {
		var s StockOpnameDetail
		err := rows.Scan(&s.ID, &s.WarehouseID, &s.PIC, &s.TanggalOpname, &s.Status, &s.WarehouseNama)
		if err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return res, nil
}

func (r *Repository) GetOpnameDetails(soID int) ([]OpnameDetailWithNames, error) {
	query := `
		SELECT od.id, od.stock_opname_id, od.bin_id, od.item_id, od.qty_sistem, od.qty_fisik, od.selisih,
		       b.kode_bin, i.sku, i.nama, i.unit
		FROM opname_details od
		JOIN bins b ON od.bin_id = b.id
		JOIN items i ON od.item_id = i.id
		WHERE od.stock_opname_id = $1
		ORDER BY b.kode_bin, i.nama
	`
	rows, err := r.db.Query(query, soID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []OpnameDetailWithNames
	for rows.Next() {
		var d OpnameDetailWithNames
		err := rows.Scan(
			&d.ID, &d.StockOpnameID, &d.BinID, &d.ItemID, &d.QtySistem, &d.QtyFisik, &d.Selisih,
			&d.KodeBin, &d.SKU, &d.ItemNama, &d.Unit,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, d)
	}
	return res, nil
}

func (r *Repository) UpdateStockOpnameStatusWithTx(tx *sql.Tx, id int, status string) error {
	_, err := tx.Exec("UPDATE stock_opnames SET status = $1 WHERE id = $2", status, id)
	return err
}

func (r *Repository) UpdateInventoryStockQtyDirectly(tx *sql.Tx, binID, itemID int, qty int) error { 
	_, err := tx.Exec("DELETE FROM inventory_stocks WHERE bin_id = $1 AND item_id = $2 AND status = 'available'", binID, itemID)
	if err != nil {
		return err
	}

	if qty > 0 {
		_, err = tx.Exec(`
			INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at)
			VALUES ($1, $2, 'OPNAME-ADJ', $3, 'available', $4)`,
			binID, itemID, qty, time.Now())
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) GetSystemStocksForWarehouse(warehouseID int) ([]SystemStockForOpname, error) {
	query := `
		SELECT b.id, s.item_id, COALESCE(SUM(s.qty), 0)
		FROM bins b
		JOIN racks r ON b.rack_id = r.id
		LEFT JOIN inventory_stocks s ON s.bin_id = b.id AND s.status = 'available'
		WHERE r.warehouse_id = $1
		GROUP BY b.id, s.item_id
	`
	rows, err := r.db.Query(query, warehouseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []SystemStockForOpname
	for rows.Next() {
		var s SystemStockForOpname
		var itemID sql.NullInt64
		if err := rows.Scan(&s.BinID, &itemID, &s.QtySistem); err != nil {
			return nil, err
		}
		if itemID.Valid {
			s.ItemID = int(itemID.Int64)
			res = append(res, s)
		}
	}
	return res, nil
}

func (r *Repository) CreateStockMovement(tx *sql.Tx, sm *StockMovement) error {
	query := `INSERT INTO stock_movements (item_id, src_bin_id, dest_bin_id, qty, tipe_mutasi, operator, created_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	return tx.QueryRow(query, sm.ItemID, sm.SrcBinID, sm.DestBinID, sm.Qty, sm.TipeMutasi, sm.Operator, sm.CreatedAt).Scan(&sm.ID)
}

func (r *Repository) GetStockMovements() ([]StockMovementWithDetails, error) {
	query := `
		SELECT sm.id, sm.item_id, sm.src_bin_id, sm.dest_bin_id, sm.qty, sm.tipe_mutasi, sm.operator, sm.created_at,
		       i.nama, i.sku, b1.kode_bin as src_kode, b2.kode_bin as dest_kode
		FROM stock_movements sm
		JOIN items i ON sm.item_id = i.id
		LEFT JOIN bins b1 ON sm.src_bin_id = b1.id
		LEFT JOIN bins b2 ON sm.dest_bin_id = b2.id
		ORDER BY sm.created_at DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []StockMovementWithDetails
	for rows.Next() {
		var sm StockMovementWithDetails
		err := rows.Scan(
			&sm.ID, &sm.ItemID, &sm.SrcBinID, &sm.DestBinID, &sm.Qty, &sm.TipeMutasi, &sm.Operator, &sm.CreatedAt,
			&sm.ItemNama, &sm.SKU, &sm.SrcBinKode, &sm.DestBinKode,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, sm)
	}
	return res, nil
}
