package handler

import (
	"bytes"
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"unsafe"

	"wms-lite/internal/repository"
	"wms-lite/internal/service"
)

type itemSelect struct {
	ID   int
	SKU  string
	Nama string
}

type binSelect struct {
	ID            int
	KodeBin       string
	KodeRak       string
	WarehouseNama string
}

// Reflection helper to access unexported repo field on Service
func (h *Handler) getRepo() *repository.Repository {
	val := reflect.ValueOf(h.svc).Elem()
	repoField := val.FieldByName("repo")
	return *(**repository.Repository)(unsafe.Pointer(repoField.UnsafeAddr()))
}

// Reflection helper to access unexported db field on Repository
func (h *Handler) getDB() *sql.DB {
	repo := h.getRepo()
	val := reflect.ValueOf(repo).Elem()
	dbField := val.FieldByName("db")
	return *(**sql.DB)(unsafe.Pointer(dbField.UnsafeAddr()))
}

func (h *Handler) getItemsForSelect() ([]itemSelect, error) {
	db := h.getDB()
	rows, err := db.Query("SELECT id, sku, nama FROM items ORDER BY sku")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []itemSelect
	for rows.Next() {
		var it itemSelect
		if err := rows.Scan(&it.ID, &it.SKU, &it.Nama); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, nil
}

func (h *Handler) getBinsForSelect() ([]binSelect, error) {
	db := h.getDB()
	rows, err := db.Query(`
		SELECT b.id, b.kode_bin, r.kode_rak, w.nama 
		FROM bins b 
		JOIN racks r ON b.rack_id = r.id 
		JOIN warehouses w ON r.warehouse_id = w.id 
		ORDER BY w.nama, r.kode_rak, b.kode_bin
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bins []binSelect
	for rows.Next() {
		var bn binSelect
		if err := rows.Scan(&bn.ID, &bn.KodeBin, &bn.KodeRak, &bn.WarehouseNama); err != nil {
			return nil, err
		}
		bins = append(bins, bn)
	}
	return bins, nil
}

// Receiving renders the goods receiving page with PO list and item/bin dropdowns.
func (h *Handler) Receiving(w http.ResponseWriter, r *http.Request) {
	operator, err := h.GetSessionOperator(r)
	if err != nil || operator == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	pos, err := h.svc.GetPurchaseOrders()
	if err != nil {
		http.Error(w, "Failed to get purchase orders: "+err.Error(), http.StatusInternalServerError)
		return
	}

	items, err := h.getItemsForSelect()
	if err != nil {
		http.Error(w, "Failed to get items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	bins, err := h.getBinsForSelect()
	if err != nil {
		http.Error(w, "Failed to get bins: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/receiving.html")
	if err != nil {
		log.Printf("Warning: receiving template missing, fallback raw form executed. Error: %v", err)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fallbackReceivingHTML(w, pos, items, bins, operator, r.URL.Query().Get("success"), r.URL.Query().Get("error"))
		return
	}

	data := map[string]interface{}{
		"PurchaseOrders": pos,
		"Items":          items,
		"Bins":           bins,
		"Operator":       operator,
		"Success":        r.URL.Query().Get("success"),
		"Error":          r.URL.Query().Get("error"),
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ReceivingLog handles the inbound goods receipt execution POST request.
func (h *Handler) ReceivingLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	operator, err := h.GetSessionOperator(r)
	if err != nil || operator == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	err = r.ParseForm()
	if err != nil {
		http.Redirect(w, r, "/receiving?error=Bad+Request", http.StatusSeeOther)
		return
	}

	poIDStr := r.FormValue("po_id")
	poID, err := strconv.Atoi(poIDStr)
	if err != nil || poID <= 0 {
		http.Redirect(w, r, "/receiving?error=Invalid+Purchase+Order+ID", http.StatusSeeOther)
		return
	}

	itemIDs := r.Form["item_id[]"]
	binIDs := r.Form["bin_id[]"]
	qtys := r.Form["qty[]"]
	statuses := r.Form["status[]"]

	var itemsInput []service.ReceivingItemInput

	if len(itemIDs) > 0 {
		for i := 0; i < len(itemIDs); i++ {
			itmID, _ := strconv.Atoi(itemIDs[i])
			bnID, _ := strconv.Atoi(binIDs[i])
			q, _ := strconv.Atoi(qtys[i])
			st := "available"
			if i < len(statuses) {
				st = statuses[i]
			}
			if itmID > 0 && bnID > 0 && q > 0 {
				itemsInput = append(itemsInput, service.ReceivingItemInput{
					ItemID:      itmID,
					BinID:       bnID,
					QtyReceived: q,
					Status:      st,
				})
			}
		}
	} else {
		itmIDStr := r.FormValue("item_id")
		bnIDStr := r.FormValue("bin_id")
		qStr := r.FormValue("qty")
		st := r.FormValue("status")
		if st == "" {
			st = "available"
		}

		itmID, _ := strconv.Atoi(itmIDStr)
		bnID, _ := strconv.Atoi(bnIDStr)
		q, _ := strconv.Atoi(qStr)

		if itmID > 0 && bnID > 0 && q > 0 {
			itemsInput = append(itemsInput, service.ReceivingItemInput{
				ItemID:      itmID,
				BinID:       bnID,
				QtyReceived: q,
				Status:      st,
			})
		}
	}

	if len(itemsInput) == 0 {
		http.Redirect(w, r, "/receiving?error=Mohon+isi+minimal+satu+barang+dengan+jumlah+valid", http.StatusSeeOther)
		return
	}

	err = h.svc.ReceiveGoods(poID, operator, itemsInput)
	if err != nil {
		http.Redirect(w, r, "/receiving?error="+err.Error(), http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/receiving?success=Penerimaan+barang+berhasil+dicatat+dan+stok+telah+diperbarui", http.StatusSeeOther)
}

func fallbackReceivingHTML(w http.ResponseWriter, pos []repository.PurchaseOrder, items []itemSelect, bins []binSelect, operator, success, errorVal string) {
	var poOptions bytes.Buffer
	for _, po := range pos {
		poOptions.WriteString(fmt.Sprintf(`<option value="%d">%s - %s (%s)</option>`, po.ID, po.PONumber, po.Supplier, po.Status))
	}

	var itemOptions bytes.Buffer
	for _, it := range items {
		itemOptions.WriteString(fmt.Sprintf(`<option value="%d">%s - %s</option>`, it.ID, it.SKU, it.Nama))
	}

	var binOptions bytes.Buffer
	for _, bn := range bins {
		binOptions.WriteString(fmt.Sprintf(`<option value="%d">%s [%s - %s]</option>`, bn.ID, bn.KodeBin, bn.WarehouseNama, bn.KodeRak))
	}

	var alertHTML string
	if success != "" {
		alertHTML = fmt.Sprintf(`
			<div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-6">
				<p class="font-bold">Sukses!</p>
				<p>%s</p>
			</div>
		`, success)
	} else if errorVal != "" {
		alertHTML = fmt.Sprintf(`
			<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-6">
				<p class="font-bold">Gagal!</p>
				<p>%s</p>
			</div>
		`, errorVal)
	}

	var poRows bytes.Buffer
	for _, po := range pos {
		badgeColor := "bg-slate-100 text-slate-800"
		if po.Status == "completed" {
			badgeColor = "bg-green-100 text-green-800"
		} else if po.Status == "partial" {
			badgeColor = "bg-yellow-100 text-yellow-800"
		} else if po.Status == "pending" {
			badgeColor = "bg-blue-100 text-blue-800"
		}
		poRows.WriteString(fmt.Sprintf(`
			<tr class="border-b">
				<td class="px-4 py-3 text-sm text-slate-700 font-medium">%s</td>
				<td class="px-4 py-3 text-sm text-slate-600">%s</td>
				<td class="px-4 py-3 text-sm">
					<span class="px-2 py-1 text-xs font-semibold rounded-full %s">%s</span>
				</td>
			</tr>
		`, po.PONumber, po.Supplier, badgeColor, po.Status))
	}
	if len(pos) == 0 {
		poRows.WriteString(`
			<tr>
				<td colspan="3" class="px-4 py-6 text-sm text-center text-slate-500">Tidak ada Purchase Order</td>
			</tr>
		`)
	}

	w.Write([]byte(fmt.Sprintf(`
		<!DOCTYPE html>
		<html lang="id">
		<head>
			<meta charset="UTF-8">
			<title>Penerimaan Barang (Receiving) - WMS Lite</title>
			<script src="https://cdn.tailwindcss.com"></script>
		</head>
		<body class="bg-slate-100 font-sans">
			<div class="min-h-screen flex flex-col">
				<!-- Navbar Header -->
				<header class="bg-slate-800 text-white shadow-md px-6 py-4 flex justify-between items-center">
					<div class="flex items-center space-x-4">
						<h1 class="text-xl font-bold tracking-wider">WMS Lite</h1>
						<span class="bg-slate-700 text-slate-300 text-xs px-2.5 py-1 rounded-md">Gudang Cabang</span>
					</div>
					<div class="flex items-center space-x-4">
						<span class="text-sm text-slate-300">Operator: <strong>%s</strong></span>
						<a href="/logout" class="bg-red-600 hover:bg-red-700 text-white text-xs px-3 py-1.5 rounded transition">Keluar</a>
					</div>
				</header>

				<!-- Main Area -->
				<div class="flex-1 flex flex-col md:flex-row">
					<!-- Sidebar -->
					<nav class="w-full md:w-64 bg-white border-r border-slate-200 p-6 space-y-2 shrink-0">
						<p class="text-xs font-semibold text-slate-400 uppercase tracking-wider mb-3">Menu Navigasi</p>
						<a href="/" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Dashboard</a>
						<a href="/warehouses" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Visualisasi Gudang</a>
						<a href="/receiving" class="flex items-center space-x-2 p-2 rounded-md bg-blue-50 text-blue-700 font-medium transition">Inbound (Receiving)</a>
						<a href="/issuing/fifo-suggestion" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Outbound (FIFO Picking)</a>
						<a href="/transfers" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Mutasi Antar Gudang</a>
						<a href="/opname" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Stock Opname</a>
						<a href="/stock/search" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Pencarian Stok</a>
						<a href="/reports/mutasi" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Laporan Harian</a>
					</nav>

					<!-- Content Window -->
					<main class="flex-1 p-8">
						%s
						
						<div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
							<!-- Left Column: PO List -->
							<div class="bg-white rounded-lg shadow border border-slate-200 p-6 lg:col-span-1">
								<h2 class="text-lg font-bold text-slate-800 mb-4">Daftar Purchase Order (PO)</h2>
								<div class="overflow-x-auto">
									<table class="min-w-full table-auto">
										<thead>
											<tr class="bg-slate-50 border-b">
												<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">PO Number</th>
												<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">Supplier</th>
												<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">Status</th>
											</tr>
										</thead>
										<tbody>
											%s
										</tbody>
									</table>
								</div>
							</div>

							<!-- Right Column: Receiving Form -->
							<div class="bg-white rounded-lg shadow border border-slate-200 p-6 lg:col-span-2">
								<h2 class="text-lg font-bold text-slate-800 mb-4">Log Penerimaan Barang Baru (Inbound)</h2>
								<form action="/receiving/log" method="POST" class="space-y-6">
									<!-- Select PO Header -->
									<div>
										<label class="block text-sm font-semibold text-slate-700">Pilih Dokumen PO</label>
										<select name="po_id" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2.5 border text-sm focus:ring-blue-500 focus:border-blue-500">
											<option value="">-- Pilih Dokumen PO yang Sesuai --</option>
											%s
										</select>
									</div>

									<!-- Dynamic Rows for Received Items -->
									<div>
										<div class="flex justify-between items-center mb-3">
											<label class="text-sm font-semibold text-slate-700">Daftar Barang yang Diterima</label>
											<button type="button" onclick="addRow()" class="bg-blue-600 hover:bg-blue-700 text-white text-xs px-3 py-1.5 rounded flex items-center space-x-1 transition">
												<span>+ Tambah Baris</span>
											</button>
										</div>

										<div id="items-container" class="space-y-4">
											<!-- Loaded dynamically by JS -->
										</div>
									</div>

									<!-- Action buttons -->
									<div class="pt-4 border-t border-slate-100 flex justify-end">
										<button type="submit" class="px-6 py-2.5 bg-green-600 hover:bg-green-700 text-white text-sm font-semibold rounded shadow transition">
											Simpan Penerimaan Barang
										</button>
									</div>
								</form>
							</div>
						</div>
					</main>
				</div>
			</div>

			<script>
				let rowCount = 0;
				const itemOptions = `%s`;
				const binOptions = `%s`;

				function addRow() {
					const container = document.getElementById('items-container');
					const rowId = 'row-' + rowCount;
					const html = `
						<div id="${rowId}" class="grid grid-cols-1 md:grid-cols-4 gap-4 p-4 bg-slate-50 border border-slate-200 rounded-md relative shadow-sm">
							<div>
								<label class="block text-xs font-semibold text-slate-500 uppercase">Barang</label>
								<select name="item_id[]" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2 border text-sm focus:ring-blue-500 focus:border-blue-500">
									<option value="">-- Pilih Barang --</option>
									${itemOptions}
								</select>
							</div>
							<div>
								<label class="block text-xs font-semibold text-slate-500 uppercase">Alokasi Bin</label>
								<select name="bin_id[]" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2 border text-sm focus:ring-blue-500 focus:border-blue-500">
									<option value="">-- Pilih Bin --</option>
									${binOptions}
								</select>
							</div>
							<div>
								<label class="block text-xs font-semibold text-slate-500 uppercase">Jumlah (Qty)</label>
								<input type="number" name="qty[]" min="1" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2 border text-sm focus:ring-blue-500 focus:border-blue-500">
							</div>
							<div>
								<label class="block text-xs font-semibold text-slate-500 uppercase">Status Kualitas</label>
								<div class="flex items-center space-x-2 mt-1">
									<select name="status[]" required class="block w-full rounded border-slate-300 shadow-sm p-2 border text-sm focus:ring-blue-500 focus:border-blue-500">
										<option value="available">Normal (Available)</option>
										<option value="damaged">Rusak (Damaged)</option>
										<option value="quarantine">Karantina (Quarantine)</option>
									</select>
									<button type="button" onclick="removeRow('${rowId}')" class="p-2 bg-red-100 hover:bg-red-200 text-red-700 rounded-md transition">
										<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
											<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
										</svg>
									</button>
								</div>
							</div>
						</div>
					`;
					container.insertAdjacentHTML('beforeend', html);
					rowCount++;
				}

				function removeRow(id) {
					const el = document.getElementById(id);
					if (el) el.remove();
				}

				// Draw initial row on load
				window.onload = function() {
					addRow();
				};
			</script>
		</body>
		</html>
	`, operator, alertHTML, poRows.String(), poOptions.String(), itemOptions.String(), binOptions.String()))) 
}
