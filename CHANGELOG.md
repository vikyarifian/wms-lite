# Changelog

All notable changes to the WMS Lite project are documented in this file.

## [1.1.0] - 2022-09-12

### Added
- **Inter-Warehouse Transfer (Mutasi Antar Gudang):** Multi-step transfer workflow (Requested, In-Transit, Received, Cancelled).
- **CSV Report Export:** Added daily inventory mutation summary export (`Laporan Mutasi Stok`).
- **Printable Labels:** Printable layout templates for bin location labels and item barcode tags.
- **Go 1.18 toolchain compatibility upgrade.**

### Fixed
- Resolved discrepancy in stock count calculations during concurrent partial receiving sessions.
- Fixed broken layout on Alpine.js dropdowns inside HTMX partial view updates.
- Corrected timezone handling for timestamp logging (forced Asia/Jakarta +07:00 context).

## [1.0.0] - 2022-05-18

### Added
- **Goods Receiving (Penerimaan Barang):** Purchase Order receiving form with partial delivery support and damaged item quarantine flagging.
- **Goods Issuing (Pengeluaran Barang):** Automatic First-In, First-Out (FIFO) picking location recommendation algorithm.
- **Stock Opname Module:** Physical audit cycle creation, discrepancy input forms, and automatic adjustment balance logs.
- **HTMX Search Engine:** Live filtering for stock item numbers across active warehouses.
- **Dashboard Alerts:** Category low-stock threshold warning panel.
- **Audit Log:** Comprehensive stock movement history table recording user ID, action, timestamp, and location shift.

## [0.2.0-beta] - 2022-03-04

### Added
- Multi-warehouse rack and bin allocation schema setup.
- PostgreSQL 14 database schema migrations and indexing.
- Alpine.js 3 integration for interactive UI components.
- Initial Tailwind CSS 3 styling setup.

## [0.1.0-alpha] - 2022-01-20

### Added
- Project initialization, Go standard HTTP server setup.
- Basic database connection handling and environment configuration parser.
