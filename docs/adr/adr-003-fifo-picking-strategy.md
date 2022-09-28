# ADR 003: FIFO Picking Strategy for Stock Issuing (Pengeluaran Barang)

## Status
Accepted

## Context
In our branch warehouses (*gudang cabang*), we have been facing challenges with stock rotation and tracking. Frequently, old items remain at the back of the racks while newly received goods are issued first. This has resulted in expired items, damaged goods (*barang rusak*), and untracked leftovers (*stok gantung*). During weekly stock opname, Pak Bambang has to manually reconcile physical stock against printed Excel sheets, which is slow and error-prone.

To solve this, we need a standard, automated FIFO (First-In, First-Out) picking suggestion algorithm when users execute *Pengeluaran Barang* (Goods Issuing). The system must guide the operator to pick items from specific rack and bin locations based on the oldest arrival dates first.

## Decision
We will implement an automated FIFO suggestion logic in the service layer when issuing stock:

1. **SQL Query Logic**:
   The FIFO algorithm will query the `inventory_stocks` table joined with `bins`, `racks`, and `warehouses`.
   - It will only suggest stock with the status `available`. Stock with statuses `damaged` or `quarantine` will be strictly excluded from picking suggestions.
   - The query will sort inventory records by the `received_at` timestamp in ascending (`ASC`) order.
   - It will return a sequence of suggested bin locations and quantities to pick until the requested total quantity is satisfied.

2. **UI Visual Helper**:
   The `GET /issuing/fifo-suggestion` handler will render an HTMX-driven visual sequence showing:
   - Target Warehouse & Item SKU.
   - Chronological list of bins to visit (e.g., Rack Zone A -> Bin A-01 -> Qty: 10, then Rack Zone B -> Bin B-03 -> Qty: 5).
   - Visual sequence numbers (1, 2, 3...) so operators can navigate the warehouse layout efficiently.

3. **Fallback Handling**:
   If the exact requested quantity cannot be fully fulfilled from a single bin, the algorithm will suggest partial picks across multiple bins chronologically.

## Consequences
- **Positive**: Reduces human error and ensures older stock is cleared first, reducing wastage, expired stock, and *stok gantung*.
- **Positive**: Pak Bambang and operators no longer need to guess or manually look at historical Excel logs to decide which shelf to pick from.
- **Negative**: The query relies heavily on accurate `received_at` timestamps in `inventory_stocks`. If data entry for inbound goods (*Penerimaan Barang*) is delayed or incorrect, the FIFO suggestion order will also be inaccurate. This requires strict operational discipline on receiving logs.
- **Performance**: High volume of concurrent FIFO calculations might slow down if the `inventory_stocks(item_id, received_at, status)` index is not properly optimized. We will ensure the index creation is included in our database migrations.
