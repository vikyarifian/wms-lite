package service

import (
	database/sql
	"fmt"
	"os"
	testing"
	time"

	_ "github.com/lib/pq"
	"wms-lite/internal/repository"
)

func getTestDB(t *testing.T) *sql.DB {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
	}
	pass := os.Getenv("DB_PASSWORD")
	if pass == "" {
		pass = "postgrespassword"
	}
	dbname := os.Getenv("DB_NAME")
	if dbname == "" {
		dbname = "wms_lite_test"
	}
	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, pass, dbname, sslmode)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Skipping integration test; database not reachable: %v", err)
	}

	return db
}

func setupSchema(t *testing.T, db *sql.DB) {
	downPath := "../../migrations/000001_init_schema.down.sql"
	downContent, err := os.ReadFile(downPath)
	if err != nil {
		downPath = "../migrations/000001_init_schema.down.sql"
		downContent, err = os.ReadFile(downPath)
	}
	if err == nil {
		_, _ = db.Exec(string(downContent))
	}

	upPath := "../../migrations/000001_init_schema.up.sql"
	upContent, err := os.ReadFile(upPath)
	if err != nil {
		upPath = "../migrations/000001_init_schema.up.sql"
		upContent, err = os.ReadFile(upPath)
		if err != nil {
		t.Fatalf("Failed to read up migration file: %v", err)
		}
	}

	_, err = db.Exec(string(upContent))
	if err != nil {
		t.Fatalf("Failed to run up migrations: %v", err)
	}
}

func TestGetFIFOPickingSuggestions(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	setupSchema(t, db)

	repo := repository.NewRepository(db)
	svc := NewService(repo)

	var whID int
	err := db.QueryRow("INSERT INTO warehouses (nama, lokasi, kapasitas_m3) VALUES ($1, $2, $3) RETURNING id",
		"Gudang Utama Test", "Jakarta", 100.0).Scan(&whID)
	if err != nil {
		t.Fatalf("Failed to seed warehouse: %v", err)
	}

	var rackID int
	err = db.QueryRow("INSERT INTO racks (warehouse_id, kode_rak, zona) VALUES ($1, $2, $3) RETURNING id",
		whID, "RAK-TEST-01", "Fast Zone").Scan(&rackID)
	if err != nil {
		t.Fatalf("Failed to seed rack: %v", err)
	}

	var bin1ID, bin2ID int
	err = db.QueryRow("INSERT INTO bins (rack_id, kode_bin, volume_maks_m3, volume_terisi_m3) VALUES ($1, $2, $3, $4) RETURNING id",
		rackID, "BIN-TEST-01", 10.0, 1.0).Scan(&bin1ID)
	if err != nil {
		t.Fatalf("Failed to seed bin 1: %v", err)
	}
	err = db.QueryRow("INSERT INTO bins (rack_id, kode_bin, volume_maks_m3, volume_terisi_m3) VALUES ($1, $2, $3, $4) RETURNING id",
		rackID, "BIN-TEST-02", 10.0, 2.0).Scan(&bin2ID)
	if err != nil {
		t.Fatalf("Failed to seed bin 2: %v", err)
	}

	var itemID int
	err = db.QueryRow("INSERT INTO items (sku, nama, kategori, unit, threshold_stok) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		"TST-ITEM-001", "Barang Uji FIFO", "Elektronik", "Unit", 10).Scan(&itemID)
	if err != nil {
		t.Fatalf("Failed to seed item: %v", err)
	}

	now := time.Now()

	_, err = db.Exec("INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES ($1, $2, $3, $4, $5, $6)",
		bin1ID, itemID, "BCH-A", 10, "available", now.Add(-5*24*time.Hour))
	if err != nil {
		t.Fatalf("Failed to insert stock 1: %v", err)
	}

	_, err = db.Exec("INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES ($1, $2, $3, $4, $5, $6)",
		bin2ID, itemID, "BCH-B", 20, "available", now.Add(-2*24*time.Hour))
	if err != nil {
		t.Fatalf("Failed to insert stock 2: %v", err)
	}

	_, err = db.Exec("INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES ($1, $2, $3, $4, $5, $6)",
		bin1ID, itemID, "BCH-C", 15, "available", now.Add(-10*24*time.Hour))
	if err != nil {
		t.Fatalf("Failed to insert stock 3: %v", err)
	}

	_, err = db.Exec("INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES ($1, $2, $3, $4, $5, $6)",
		bin2ID, itemID, "BCH-D", 5, "damaged", now.Add(-1*24*time.Hour))
	if err != nil {
		t.Fatalf("Failed to insert stock 4: %v", err)
	}

	suggestions, err := svc.GetFIFOPickingSuggestions(itemID, 20)
	if err != nil {
		t.Fatalf("Error getting suggestions: %v", err)
	}

	if len(suggestions) != 2 {
		t.Fatalf("Expected 2 suggestions, got %d", len(suggestions))
	}

	if suggestions[0].BatchNo != "BCH-C" {
		t.Errorf("Expected first suggestion to be BCH-C, got %s", suggestions[0].BatchNo)
	}
	if suggestions[0].QtyToPick != 15 {
		t.Errorf("Expected QtyToPick for BCH-C to be 15, got %d", suggestions[0].QtyToPick)
	}

	if suggestions[1].BatchNo != "BCH-A" {
		t.Errorf("Expected second suggestion to be BCH-A, got %s", suggestions[1].BatchNo)
	}
	if suggestions[1].QtyToPick != 5 {
		t.Errorf("Expected QtyToPick for BCH-A to be 5, got %d", suggestions[1].QtyToPick)
	}

	suggsLarge, err := svc.GetFIFOPickingSuggestions(itemID, 50)
	if err != nil {
		t.Fatalf("Error getting suggestions: %v", err)
	}

	totalQtySuggested := 0
	for _, s := range suggsLarge {
		totalQtySuggested += s.QtyToPick
	}
	if totalQtySuggested != 45 {
		t.Errorf("Expected total suggested quantity to be 45, got %d", totalQtySuggested)
	}
}

func TestDispatchFIFO(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	setupSchema(t, db)

	repo := repository.NewRepository(db)
	svc := NewService(repo)

	var whID int
	_ = db.QueryRow("INSERT INTO warehouses (nama, lokasi, kapasitas_m3) VALUES ($1, $2, $3) RETURNING id",
		"Gudang Dispatch Test", "Surabaya", 150.0).Scan(&whID)

	var rackID int
	_ = db.QueryRow("INSERT INTO racks (warehouse_id, kode_rak, zona) VALUES ($1, $2, $3) RETURNING id",
		whID, "RAK-DISP-01", "Fast Zone").Scan(&rackID)

	var bin1ID, bin2ID int
	_ = db.QueryRow("INSERT INTO bins (rack_id, kode_bin, volume_maks_m3, volume_terisi_m3) VALUES ($1, $2, $3, $4) RETURNING id",
		rackID, "BIN-DISP-01", 10.0, 5.0).Scan(&bin1ID)
	_ = db.QueryRow("INSERT INTO bins (rack_id, kode_bin, volume_maks_m3, volume_terisi_m3) VALUES ($1, $2, $3, $4) RETURNING id",
		rackID, "BIN-DISP-02", 10.0, 5.0).Scan(&bin2ID)

	var itemID int
	_ = db.QueryRow("INSERT INTO items (sku, nama, kategori, unit, threshold_stok) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		"DISP-ITEM-001", "Barang Dispatch", "Elektronik", "Unit", 5).Scan(&itemID)

	now := time.Now()
	_, _ = db.Exec("INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES ($1, $2, $3, $4, $5, $6)",
		bin1ID, itemID, "BCH-X", 10, "available", now.Add(-10*24*time.Hour))
	_, _ = db.Exec("INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES ($1, $2, $3, $4, $5, $6)",
		bin2ID, itemID, "BCH-Y", 20, "available", now.Add(-5*24*time.Hour))

	err := svc.DispatchFIFO(itemID, 12, "Pak Bambang")
	if err != nil {
		t.Fatalf("DispatchFIFO failed: %v", err)
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM inventory_stocks WHERE batch_no = 'BCH-X'").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query stock A: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected BCH-X to be fully deleted, but row still exists (count = %d)", count)
	}

	var qtyY int
	err = db.QueryRow("SELECT qty FROM inventory_stocks WHERE batch_no = 'BCH-Y'").Scan(&qtyY)
	if err != nil {
		t.Fatalf("Failed to query stock B: %v", err)
	}
	if qtyY != 18 {
		t.Errorf("Expected BCH-Y to have 18 units left, got %d", qtyY)
	}

	rows, err := db.Query("SELECT qty, tipe_mutasi, operator FROM stock_movements WHERE item_id = $1 ORDER BY id ASC", itemID)
	if err != nil {
		t.Fatalf("Failed to query movements: %v", err)
	}
	defer rows.Close()

	var moves []struct {
		qty        int
		tipeMutasi string
		operator   string
	}
	for rows.Next() {
		var m struct {
			qty        int
			tipeMutasi string
			operator   string
		}
		if err := rows.Scan(&m.qty, &m.tipeMutasi, &m.operator); err != nil {
			t.Fatalf("Scan error: %v", err)
		}
		moves = append(moves, m)
	}

	if len(moves) != 2 {
		t.Fatalf("Expected exactly 2 stock movements recorded, got %d", len(moves))
	}

	if moves[0].qty != 10 || moves[0].tipeMutasi != "DISPATCH" || moves[0].operator != "Pak Bambang" {
		t.Errorf("First movement incorrect: %+v", moves[0])
	}
	if moves[1].qty != 2 || moves[1].tipeMutasi != "DISPATCH" || moves[1].operator != "Pak Bambang" {
		t.Errorf("Second movement incorrect: %+v", moves[1])
	}
}
