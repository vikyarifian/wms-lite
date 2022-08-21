-- Drop tables in reverse order of creation to prevent foreign key violations
DROP TABLE IF EXISTS stock_movements CASCADE;
DROP TABLE IF EXISTS opname_details CASCADE;
DROP TABLE IF EXISTS stock_opnames CASCADE;
DROP TABLE IF EXISTS transfer_items CASCADE;
DROP TABLE IF EXISTS transfer_requests CASCADE;
DROP TABLE IF EXISTS receiving_items CASCADE;
DROP TABLE IF EXISTS receiving_logs CASCADE;
DROP TABLE IF EXISTS purchase_orders CASCADE;
DROP TABLE IF EXISTS inventory_stocks CASCADE;
DROP TABLE IF EXISTS items CASCADE;
DROP TABLE IF EXISTS bins CASCADE;
DROP TABLE IF EXISTS racks CASCADE;
DROP TABLE IF EXISTS warehouses CASCADE;
