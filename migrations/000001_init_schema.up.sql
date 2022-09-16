-- Create Warehouses Table
CREATE TABLE warehouses (
    id SERIAL PRIMARY KEY,
    nama VARCHAR(100) NOT NULL,
    lokasi VARCHAR(255) NOT NULL,
    kapasitas_m3 NUMERIC(10, 2) NOT NULL DEFAULT 0.00
);

-- Create Racks Table
CREATE TABLE racks (
    id SERIAL PRIMARY KEY,
    warehouse_id INT NOT NULL REFERENCES warehouses(id) ON DELETE CASCADE,
    kode_rak VARCHAR(50) NOT NULL,
    zona VARCHAR(50) NOT NULL
);

-- Create Bins Table
CREATE TABLE bins (
    id SERIAL PRIMARY KEY,
    rack_id INT NOT NULL REFERENCES racks(id) ON DELETE CASCADE,
    kode_bin VARCHAR(50) NOT NULL,
    volume_maks_m3 NUMERIC(10, 2) NOT NULL DEFAULT 0.00,
    volume_terisi_m3 NUMERIC(10, 2) NOT NULL DEFAULT 0.00
);

-- Create Items Table
CREATE TABLE items (
    id SERIAL PRIMARY KEY,
    sku VARCHAR(100) UNIQUE NOT NULL,
    nama VARCHAR(255) NOT NULL,
    kategori VARCHAR(100) NOT NULL,
    unit VARCHAR(20) NOT NULL,
    threshold_stok INT NOT NULL DEFAULT 0
);

-- Create Inventory Stocks Table
CREATE TABLE inventory_stocks (
    id SERIAL PRIMARY KEY,
    bin_id INT NOT NULL REFERENCES bins(id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    batch_no VARCHAR(100) NOT NULL,
    qty INT NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'damaged', 'quarantine')),
    received_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create Purchase Orders Table
CREATE TABLE purchase_orders (
    id SERIAL PRIMARY KEY,
    po_number VARCHAR(100) UNIQUE NOT NULL,
    supplier VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'pending', 'partial', 'completed', 'cancelled'))
);

-- Create Receiving Logs Table
CREATE TABLE receiving_logs (
    id SERIAL PRIMARY KEY,
    purchase_order_id INT NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    operator VARCHAR(100) NOT NULL,
    received_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create Receiving Items Table
CREATE TABLE receiving_items (
    id SERIAL PRIMARY KEY,
    receiving_log_id INT NOT NULL REFERENCES receiving_logs(id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    bin_id INT NOT NULL REFERENCES bins(id) ON DELETE CASCADE,
    qty_received INT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'damaged', 'quarantine'))
);

-- Create Transfer Requests Table
CREATE TABLE transfer_requests (
    id SERIAL PRIMARY KEY,
    source_warehouse_id INT NOT NULL REFERENCES warehouses(id) ON DELETE CASCADE,
    target_warehouse_id INT NOT NULL REFERENCES warehouses(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'completed', 'rejected')),
    pic VARCHAR(100) NOT NULL,
    requested_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create Transfer Items Table
CREATE TABLE transfer_items (
    id SERIAL PRIMARY KEY,
    transfer_request_id INT NOT NULL REFERENCES transfer_requests(id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    qty INT NOT NULL
);

-- Create Stock Opnames Table
CREATE TABLE stock_opnames (
    id SERIAL PRIMARY KEY,
    warehouse_id INT NOT NULL REFERENCES warehouses(id) ON DELETE CASCADE,
    pic VARCHAR(100) NOT NULL,
    tanggal_opname TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(50) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'reconciled'))
);

-- Create Opname Details Table
CREATE TABLE opname_details (
    id SERIAL PRIMARY KEY,
    stock_opname_id INT NOT NULL REFERENCES stock_opnames(id) ON DELETE CASCADE,
    bin_id INT NOT NULL REFERENCES bins(id) ON DELETE CASCADE,
    item_id INT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    qty_sistem INT NOT NULL DEFAULT 0,
    qty_fisik INT NOT NULL DEFAULT 0,
    selisih INT NOT NULL DEFAULT 0
);

-- Create Stock Movements Table
CREATE TABLE stock_movements (
    id SERIAL PRIMARY KEY,
    item_id INT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    src_bin_id INT REFERENCES bins(id) ON DELETE SET NULL,
    dest_bin_id INT REFERENCES bins(id) ON DELETE SET NULL,
    qty INT NOT NULL,
    tipe_mutasi VARCHAR(50) NOT NULL,
    operator VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Seed initial dummy data for Gudang Cabang (Pak Bambang workflow assistance)
INSERT INTO warehouses (nama, lokasi, kapasitas_m3) VALUES 
('Gudang Utama - Jakarta', 'Jl. Gatot Subroto No. 12, Jakarta Selatan', 500.00),
('Gudang Cabang - Surabaya', 'Jl. Rungkut Industri Raya No. 45, Surabaya', 300.00);

INSERT INTO racks (warehouse_id, kode_rak, zona) VALUES
(1, 'RAK-A1', 'Fast Moving'),
(1, 'RAK-B1', 'Slow Moving'),
(2, 'RAK-C1', 'Fast Moving'),
(2, 'RAK-D1', 'Quarantine Zone');

INSERT INTO bins (rack_id, kode_bin, volume_maks_m3, volume_terisi_m3) VALUES
(1, 'BIN-A1-01', 10.00, 2.50),
(1, 'BIN-A1-02', 10.00, 0.00),
(2, 'BIN-B1-01', 15.00, 5.00),
(3, 'BIN-C1-01', 8.00, 1.20),
(4, 'BIN-D1-01', 8.00, 3.00);

INSERT INTO items (sku, nama, kategori, unit, threshold_stok) VALUES
('IND-GOR-100', 'Indomie Goreng Spesial', 'Makanan', 'Karton', 50),
('KCP-BGO-200', 'Kecap Bango Manis 550ml', 'Bahan Pokok', 'Pcs', 30),
('MNC-FIL-300', 'Minyak Goreng Filma 2L', 'Bahan Pokok', 'Pcs', 100),
('SBN-LFB-400', 'Sabun Lifebuoy Merah 85g', 'Kebutuhan Harian', 'Pcs', 150);

INSERT INTO inventory_stocks (bin_id, item_id, batch_no, qty, status, received_at) VALUES
(1, 1, 'BCH-20221001-01', 40, 'available', NOW() - INTERVAL '10 days'),
(1, 2, 'BCH-20221001-02', 25, 'available', NOW() - INTERVAL '10 days'),
(3, 3, 'BCH-20220915-01', 80, 'available', NOW() - INTERVAL '25 days'),
(5, 4, 'BCH-20220808-05', 12, 'damaged', NOW() - INTERVAL '40 days');

INSERT INTO purchase_orders (po_number, supplier, status) VALUES
('PO/2022/10/0001', 'PT Sumber Alfaria Tbk', 'pending'),
('PO/2022/10/0002', 'PT Indofood CBP Sukses Makmur', 'partial');
