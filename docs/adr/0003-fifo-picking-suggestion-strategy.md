# 3. First-In, First-Out (FIFO) Rack Picking Strategy

* Date: 2022-04-05
* Status: Accepted

## Context and Problem Statement

When issuing items (Pengeluaran Barang), operators need recommendations on which rack/bin location to pick items from to reduce stock aging and waste.

## Decision Outcome

We implemented a SQL-based FIFO picking engine that queries available non-quarantined bin allocations ordered by oldest batch entry date (`received_at ASC`).

### Consequences

- Operators are automatically directed to the oldest available batch.
- Items currently tagged under status `QUARANTINE` or `DAMAGED` are excluded automatically from picking queries.
