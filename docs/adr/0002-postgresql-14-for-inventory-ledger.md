# 2. PostgreSQL 14 for Stock Movement Ledger

* Date: 2022-02-10
* Status: Accepted

## Context and Problem Statement

Inventory balances require strict ACID compliance, dynamic concurrency control during simultaneous receiving and issuing operations, and transaction audit trails.

## Decision Outcome

We will use **PostgreSQL 14** hosted on our internal corporate server infra.

### Consequences

- Uses row-level locking (`SELECT ... FOR UPDATE`) during FIFO picking calculations to prevent double-allocation of items in bins.
- Transactional audit log table guarantees history preservation for all Penerimaan, Pengeluaran, and Stock Opname actions.
