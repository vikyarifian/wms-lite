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

