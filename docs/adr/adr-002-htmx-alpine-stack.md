# ADR 002: HTMX and Alpine.js Stack for WMS Lite

## Status
Accepted

## Date
2022-02-18

## Context
Our branch warehouses (gudang cabang) currently face serious inventory synchronization issues. Physical stock-taking (opname) is highly manual, with Pak Bambang printing sheets of Excel files and manually reconciling them. The stock discrepancies often lead to damaged, returned, or quarantine items being mixed up.

To solve this, WMS Lite needs a highly interactive web interface for real-time warehouse layout mapping, live search filtering, partial receiving logs, and immediate feedback during physical opname entry.

In our 2021 projects (such as `stock-dashboard-react`), we utilized React. While powerful, Single Page Application (SPA) frameworks introduced substantial build-time complexity, heavy npm dependencies, state synchronization issues with the backend database, and slower initial loading times on aged warehouse PCs. On the other hand, traditional MPA roundtrips (used in some legacy .NET tools) feel too clunky for intensive tasks like scanning barcodes or performing live search.

We need a lightweight, interactive solution that avoids complex compilation pipelines and integrates naturally with our Go 1.17+ backend.

## Decision
We will adopt **HTMX** and **Alpine.js 3.x** as our primary frontend stack, styled with **Tailwind CSS 3.0** and rendered using Go's built-in `html/template` engine.

1. **HTMX** will handle all server-driven interactions. Instead of fetching JSON and building HTML on the client, the Go server will return partial HTML fragments. For example:
   - Live search in `/stock/search` using `hx-get` and `hx-trigger="keyup delay:500ms changed"`.
   - Inline discrepancy validation in `/opname/verify` updating partial table cells directly.
   - Dynamic updates of FIFO picking suggestions without full page refreshes.

2. **Alpine.js 3.x** will manage local, client-only UI states that do not require server logic, such as:
   - Toggling sidebar visibility or modal windows for new stock adjustments.
   - Local client-side calculation previews for rack volume/capacity visual progress bars.

3. **Tailwind CSS 3.0** will be included via CDN or pre-compiled CSS files to style the system without requiring heavy Node-based bundler pipelines during local Go execution.

## Consequences

### Positive
- **No Build Complexity:** We completely eliminate the need for Node/npm, webpack, or Vite in our CI/CD pipeline. The Go binary will serve static files directly, streamlining deployment.
- **Unified Source of Truth:** State remains on the server (the Go application and PostgreSQL 14). There is no need for client-side state management libraries (Redux/Pinia) or duplication of validation logic.
- **Extremely Lightweight:** Initial page loads are instant. Warehouse workers on older hardware running thin clients or old PCs can use the application smoothly.
- **Rapid Feature Delivery:** As a mid-level corporate developer with tight quarterly deadlines, this allows me to write standard Go handler endpoints returning small templates and build features twice as fast.

### Negative / Risks
- **Template Fragmentation:** Splitting our views into tiny HTMX-swappable fragments can lead to a messy folder structure. We must establish a strict folder layout under `web/templates/` (e.g., separating layouts, pages, and components/partials).
- **Network Overhead:** Returning HTML fragments uses slightly more bandwidth than returning minified JSON, but since our warehouses connect via dedicated corporate VPN/LAN, this overhead is negligible.
