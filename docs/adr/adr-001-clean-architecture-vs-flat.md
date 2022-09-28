# ADR 001: Clean Architecture vs Flat Layered Structure

## Status
Accepted

## Date
2022-01-15

## Context
Our branch warehouses (Gudang Cabang) are experiencing severe stock discrepancies between physical rack inventory and purchasing records. Currently, Pak Bambang has to print long Excel sheets and perform manual checks, which often causes returned and damaged items to mix up with good inventory, leading to "stok gantung" (floating stock).

To address this, we are building **WMS Lite** using Go 1.17, HTMX, and Tailwind CSS. We need a software architecture that is easy to maintain, fast to deliver within our quarterly IT deadline, and easily understood by other corporate IT developers who might take over the project.

We evaluated two main design patterns:
1. **Full Clean Architecture / Ports & Adapters (Hexagonal)**: Having strictly isolated domain models, interfaces for everything, and heavy abstraction layers.
2. **Simplified Three-Tier Layered Architecture (Flat Package)**: Splitting the app into `handler` (web presentation/HTMX), `service` (business rules like FIFO picking, opname verification), and `repository` (direct PostgreSQL 14 queries), without over-abstracting the data models.

## Decision
We decided to adopt the **Simplified Three-Tier Layered Architecture (Flat Package)**. 

The structure will be organized inside the `internal` directory:
- `internal/repository`: Handles direct SQL execution on PostgreSQL 14 (using standard `database/sql`). It maps tables like `warehouses`, `racks`, `bins`, `inventory_stocks`, and `stock_movements`.
- `internal/service`: Handles business logic such as FIFO picker algorithm, stock status transitions (available, damaged, quarantine), and low stock alert evaluations.
- `internal/handler`: Orchestrates requests, renders HTML templates using HTMX and Tailwind CSS, and manages sessions.

We will keep database models and domain models unified to avoid excessive mapping boilerplate. 

## Consequences
- **High Development Speed**: We can quickly build features (Penerimaan Barang, Mutasi, and Stock Opname) to meet the upcoming quarterly deadline.
- **Easy Maintenance**: Since the standard library `database/sql` is used alongside clear SQL queries, any corporate developer can trace bugs or add reports (Laporan Mutasi) easily.
- **Testing**: Service layers can be tested by mocking the repository layer, maintaining a target test coverage around 50-55% without writing excessive mocks for simple CRUD.
- **Slight Coupling**: The services will be slightly coupled to the database schema, but for our single PostgreSQL 14 backend, this is a highly acceptable trade-off.
