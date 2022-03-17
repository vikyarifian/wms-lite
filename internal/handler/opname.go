package handler

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"wms-lite/internal/repository"
)

// Opname handles stock opname sheet display, initiation, and final reconciliation workflows.
func (h *Handler) Opname(w http.ResponseWriter, r *http.Request) {
	operator, err := h.GetSessionOperator(r)
	if err != nil || operator == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		idStr := r.URL.Query().Get("id")
		if idStr != "" {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid ID", http.StatusBadRequest)
				return
			}
			h.renderOpnameDetail(w, r, id, operator)
			return
		}

		h.renderOpnameList(w, r, operator)
		return
	}

	if r.Method == http.MethodPost {
		action := r.FormValue("action")
		if action == "create" {
			whIDStr := r.FormValue("warehouse_id")
			whID, err := strconv.Atoi(whIDStr)
			if err != nil {
				http.Redirect(w, r, "/opname?error=Invalid+Warehouse+ID", http.StatusSeeOther)
				return
			}

			pic := r.FormValue("pic")
			if pic == "" {
				pic = operator
			}

			id, err := h.svc.CreateStockOpname(whID, pic)
			if err != nil {
				http.Redirect(w, r, "/opname?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/opname?id=%d", id), http.StatusSeeOther)
			return
		} else if action == "reconcile" {
			idStr := r.FormValue("opname_id")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Redirect(w, r, "/opname?error=Invalid+Opname+ID", http.StatusSeeOther)
				return
			}

			err = h.svc.ReconcileStockOpname(id, operator)
			if err != nil {
				http.Redirect(w, r, fmt.Sprintf("/opname?id=%d&error=%s", id, url.QueryEscape(err.Error())), http.StatusSeeOther)
				return
			}

			http.Redirect(w, r, fmt.Sprintf("/opname?id=%d&success=Stock+opname+berhasil+direkonsiliasi+dan+stok+telah+disesuaikan", id), http.StatusSeeOther)
			return
		}

		http.Error(w, "Unknown Action", http.StatusBadRequest)
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// OpnameVerify logs physical count checks and computes real-time discrepancy parameters.
func (h *Handler) OpnameVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	_, err := h.GetSessionOperator(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	detailIDStr := r.FormValue("detail_id")
	if detailIDStr == "" {
		detailIDStr = r.URL.Query().Get("detail_id")
		if detailIDStr == "" {
			http.Error(w, "Missing detail ID", http.StatusBadRequest)
			return
		}
	}

	qtyFisikStr := r.FormValue("qty_fisik")

	detailID, err := strconv.Atoi(detailIDStr)
	if err != nil {
		http.Error(w, "Invalid detail ID", http.StatusBadRequest)
		return
	}

	qtyFisik, err := strconv.Atoi(qtyFisikStr)
	if err != nil {
		http.Error(w, "Invalid physical quantity", http.StatusBadRequest)
		return
	}

	err = h.svc.VerifyOpnameDetail(detailID, qtyFisik)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	db := h.getDB()
	var qtySistem, selisih int
	err = db.QueryRow("SELECT qty_sistem, selisih FROM opname_details WHERE id = $1", detailID).Scan(&qtySistem, &selisih)
	if err != nil {
		http.Error(w, "Detail not found", http.StatusInternalServerError)
		return
	}

	badgeClass := "text-slate-600 font-medium"
	if selisih > 0 {
		badgeClass = "text-green-600 font-bold"
	} else if selisih < 0 {
		badgeClass = "text-red-600 font-bold"
	}

	selisihStr := fmt.Sprintf("%d", selisih)
	if selisih > 0 {
		selisihStr = "+" + selisihStr
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(fmt.Sprintf(`<span class="%s">%s</span>`, badgeClass, selisihStr)))
}

func (h *Handler) renderOpnameList(w http.ResponseWriter, r *http.Request, operator string) {
	whs, err := h.svc.GetWarehouses()
	if err != nil {
		http.Error(w, "Failed to get warehouses: "+err.Error(), http.StatusInternalServerError)
		return
	}

	ops, err := h.svc.GetStockOpnames()
	if err != nil {
		http.Error(w, "Failed to get stock opnames: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/opname_list.html")
	if err != nil {
		log.Printf("Warning: opname_list template missing, fallback raw HTML executed. Error: %v", err)
		fallbackOpnameListHTML(w, whs, ops, operator, r.URL.Query().Get("success"), r.URL.Query().Get("error"))
		return
	}

	data := map[string]interface{}{
		"Warehouses": whs,
		"Opnames":    ops,
		"Operator":   operator,
		"Success":    r.URL.Query().Get("success"),
		"Error":      r.URL.Query().Get("error"),
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) renderOpnameDetail(w http.ResponseWriter, r *http.Request, id int, operator string) {
	op, err := h.svc.GetStockOpnameByID(id)
	if err != nil {
		http.Error(w, "Failed to get stock opname: "+err.Error(), http.StatusInternalServerError)
		return
	}

	details, err := h.svc.GetOpnameDetails(id)
	if err != nil {
		http.Error(w, "Failed to get opname details: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/opname_detail.html")
	if err != nil {
		log.Printf("Warning: opname_detail template missing, fallback raw HTML executed. Error: %v", err)
		fallbackOpnameDetailHTML(w, op, details, operator, r.URL.Query().Get("success"), r.URL.Query().Get("error"))
		return
	}

	data := map[string]interface{}{
		"Opname":   op,
		"Details":  details,
		"Operator": operator,
		"Success":  r.URL.Query().Get("success"),
		"Error":    r.URL.Query().Get("error"),
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func fallbackOpnameListHTML(w http.ResponseWriter, whs []repository.Warehouse, ops []repository.StockOpnameDetail, operator, success, errorVal string) {
	t, err := template.New("opname_list").Parse(opnameListFallbackTemplate)
	if err != nil {
		http.Error(w, "Failed to parse fallback template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Warehouses": whs,
		"Opnames":    ops,
		"Operator":   operator,
		"Success":    success,
		"Error":      errorVal,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = t.Execute(w, data)
}

func fallbackOpnameDetailHTML(w http.ResponseWriter, op *repository.StockOpnameDetail, details []repository.OpnameDetailWithNames, operator, success, errorVal string) {
	t, err := template.New("opname_detail").Funcs(template.FuncMap{
		"formatTime": func(t time.Time) string {
			return t.In(time.Local).Format("02-01-2006 15:04:05 WIB")
		},
		"isDraft": func(status string) bool {
			return status == "draft"
		},
		"getDiscrepancyColor": func(selisih int) string {
			if selisih > 0 {
				return "text-green-600 font-bold"
			} else if selisih < 0 {
				return "text-red-600 font-bold"
			}
			return "text-slate-600 font-medium"
		},
		"formatSelisih": func(selisih int) string {
			if selisih > 0 {
				return fmt.Sprintf("+%d", selisih)
			}
			return fmt.Sprintf("%d", selisih)
		},
	}).Parse(opnameDetailFallbackTemplate)
	if err != nil {
		http.Error(w, "Failed to parse fallback template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Opname":   op,
		"Details":  details,
		"Operator": operator,
		"Success":  success,
		"Error":    errorVal,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = t.Execute(w, data)
}

const opnameListFallbackTemplate = `<!DOCTYPE html>
<html lang="id">
<head>
	<meta charset="UTF-8">
	<title>Stock Opname - WMS Lite</title>
	<script src="https://cdn.tailwindcss.com"></script>
	<script src="https://unpkg.com/htmx.org@1.7.0"></script>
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
				<span class="text-sm text-slate-300">Operator: <strong>{{.Operator}}</strong></span>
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
				<a href="/receiving" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Inbound (Receiving)</a>
				<a href="/issuing/fifo-suggestion" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Outbound (FIFO Picking)</a>
				<a href="/transfers" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Mutasi Antar Gudang</a>
				<a href="/opname" class="flex items-center space-x-2 p-2 rounded-md bg-blue-50 text-blue-700 font-medium transition">Stock Opname</a>
				<a href="/stock/search" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Pencarian Stok</a>
				<a href="/reports/mutasi" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Laporan Harian</a>
			</nav>

			<!-- Content Window -->
			<main class="flex-1 p-8">
				{{if .Success}}
				<div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-6">
					<p class="font-bold">Sukses!</p>
					<p>{{.Success}}</p>
				</div>
				{{end}}

				{{if .Error}}
				<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-6">
					<p class="font-bold">Gagal!</p>
					<p>{{.Error}}</p>
				</div>
				{{end}}

				<div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
					<!-- Left Column: Start Opname -->
					<div class="bg-white rounded-lg shadow border border-slate-200 p-6 lg:col-span-1">
						<h2 class="text-lg font-bold text-slate-800 mb-4">Mulai Stock Opname Baru</h2>
						<form action="/opname" method="POST" class="space-y-4">
							<input type="hidden" name="action" value="create">
							
							<div>
								<label class="block text-sm font-semibold text-slate-700">Pilih Gudang</label>
								<select name="warehouse_id" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2.5 border text-sm focus:ring-blue-500 focus:border-blue-500">
									<option value="">-- Pilih Gudang yang akan Di-opname --</option>
									{{range .Warehouses}}
									<option value="{{.ID}}">{{.Nama}} ({{.Lokasi}})</option>
									{{end}}
								</select>
							</div>

							<div>
								<label class="block text-sm font-semibold text-slate-700">PIC Opname</label>
								<input type="text" name="pic" value="{{.Operator}}" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2.5 border text-sm focus:ring-blue-500 focus:border-blue-500">
								<p class="text-xs text-slate-400 mt-1">Nama penanggung jawab audit fisik rak gudang.</p>
							</div>

							<button type="submit" class="w-full bg-blue-600 hover:bg-blue-700 text-white text-sm font-semibold py-2.5 rounded shadow transition">
								Inisiasi Lembar Opname (Draft)
							</button>
						</form>
					</div>

					<!-- Right Column: Opname History -->
					<div class="bg-white rounded-lg shadow border border-slate-200 p-6 lg:col-span-2">
						<h2 class="text-lg font-bold text-slate-800 mb-4">Riwayat Siklus Stock Opname</h2>
						<div class="overflow-x-auto">
							<table class="min-w-full table-auto">
								<thead>
									<tr class="bg-slate-50 border-b">
										<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">ID</th>
										<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">Gudang</th>
										<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">PIC</th>
										<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">Tanggal</th>
										<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">Status</th>
										<th class="px-4 py-2 text-left text-xs font-semibold text-slate-500 uppercase">Aksi</th>
									</tr>
								</thead>
								<tbody>
									{{range .Opnames}}
									<tr class="border-b hover:bg-slate-50">
										<td class="px-4 py-3 text-sm font-medium text-slate-700">#{{.ID}}</td>
										<td class="px-4 py-3 text-sm text-slate-600">{{.WarehouseNama}}</td>
										<td class="px-4 py-3 text-sm text-slate-600">{{.PIC}}</td>
										<td class="px-4 py-3 text-sm text-slate-500">{{.TanggalOpname.Format "02-01-2006"}}</td>
										<td class="px-4 py-3 text-sm">
											{{if eq .Status "draft"}}
											<span class="px-2 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800">Draft</span>
											{{else}}
											<span class="px-2 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">Reconciled</span>
											{{end}}
										</td>
										<td class="px-4 py-3 text-sm">
											{{if eq .Status "draft"}}
											<a href="/opname?id={{.ID}}" class="text-blue-600 hover:text-blue-800 font-semibold text-xs bg-blue-50 px-2 py-1 rounded">Lanjutkan Audit</a>
											{{else}}
											<a href="/opname?id={{.ID}}" class="text-slate-600 hover:text-slate-800 font-semibold text-xs bg-slate-100 px-2 py-1 rounded">Lihat Hasil</a>
											{{end}}
										</td>
									</tr>
									{{else}}
									<tr>
										<td colspan="6" class="px-4 py-6 text-sm text-center text-slate-500">Tidak ada riwayat stock opname</td>
									</tr>
									{{end}}
								</tbody>
							</table>
						</div>
					</div>
				</div>
			</main>
		</div>
	</div>
</body>
</html>`

const opnameDetailFallbackTemplate = `<!DOCTYPE html>
<html lang="id">
<head>
	<meta charset="UTF-8">
	<title>Detail Opname #{{.Opname.ID}} - WMS Lite</title>
	<script src="https://cdn.tailwindcss.com"></script>
	<script src="https://unpkg.com/htmx.org@1.7.0"></script>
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
				<span class="text-sm text-slate-300">Operator: <strong>{{.Operator}}</strong></span>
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
				<a href="/receiving" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Inbound (Receiving)</a>
				<a href="/issuing/fifo-suggestion" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Outbound (FIFO Picking)</a>
				<a href="/transfers" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Mutasi Antar Gudang</a>
				<a href="/opname" class="flex items-center space-x-2 p-2 rounded-md bg-blue-50 text-blue-700 font-medium transition">Stock Opname</a>
				<a href="/stock/search" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Pencarian Stok</a>
				<a href="/reports/mutasi" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Laporan Harian</a>
			</nav>

			<!-- Content Window -->
			<main class="flex-1 p-8">
				<a href="/opname" class="text-blue-600 hover:text-blue-800 text-sm font-semibold flex items-center space-x-1 mb-6">
					<span>&larr; Kembali ke Daftar Opname</span>
				</a>

				{{if .Success}}
				<div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-6">
					<p class="font-bold">Sukses!</p>
					<p>{{.Success}}</p>
				</div>
				{{end}}

				{{if .Error}}
				<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-6">
					<p class="font-bold">Gagal!</p>
					<p>{{.Error}}</p>
				</div>
				{{end}}

				<!-- Summary Header Card -->
				<div class="bg-white rounded-lg shadow border border-slate-200 p-6 mb-8">
					<div class="flex flex-col md:flex-row justify-between items-start md:items-center space-y-4 md:space-y-0">
						<div>
							<span class="text-xs font-bold text-blue-600 uppercase tracking-wide">Lembar Audit Stock Opname</span>
							<h2 class="text-2xl font-bold text-slate-800 mt-1">Opname #{{.Opname.ID}} - {{.Opname.WarehouseNama}}</h2>
							<div class="flex flex-wrap items-center gap-x-6 gap-y-2 mt-3 text-sm text-slate-600">
								<div>PIC: <strong>{{.Opname.PIC}}</strong></div>
								<div>Tanggal Audit: <strong>{{formatTime .Opname.TanggalOpname}}</strong></div>
								<div>
									Status: 
									{{if isDraft .Opname.Status}}
									<span class="px-2.5 py-1 text-xs font-semibold rounded-full bg-yellow-100 text-yellow-800">DRAFT (Pencocokan Fisik)</span>
									{{else}}
									<span class="px-2.5 py-1 text-xs font-semibold rounded-full bg-green-100 text-green-800">RECONCILED (Selesai)</span>
									{{end}}
								</div>
							</div>
						</div>

						{{if isDraft .Opname.Status}}
						<div>
							<form action="/opname" method="POST" onsubmit="return confirm('Apakah Anda yakin ingin menyelesaikan pencocokan fisik ini? Tindakan ini akan menyesuaikan data stok sistem secara permanen berdasarkan selisih fisik yang tercatat.');">
								<input type="hidden" name="action" value="reconcile">
								<input type="hidden" name="opname_id" value="{{.Opname.ID}}">
								<button type="submit" class="bg-green-600 hover:bg-green-700 text-white font-bold px-6 py-3 rounded-lg shadow-md transition">
									Selesaikan & Rekonsiliasi Stok
								</button>
							</form>
						</div>
						{{end}}
					</div>

					{{if isDraft .Opname.Status}}
					<div class="bg-amber-50 border-l-4 border-amber-500 text-amber-800 p-4 rounded-r mt-6 text-sm">
						<p class="font-bold">Panduan Operator:</p>
						<p class="mt-1">Silakan keliling rak gudang untuk mencocokkan jumlah fisik barang. Masukkan jumlah fisik pada kolom "Jumlah Fisik". Discrepancy (Selisih) akan dihitung secara langsung tanpa reload halaman menggunakan bantuan sistem HTMX. Tekan enter atau klik di luar kotak untuk menyimpan perubahan nilai fisik.</p>
					</div>
					{{else}}
					<div class="bg-slate-50 border-l-4 border-slate-500 text-slate-700 p-4 rounded-r mt-6 text-sm">
						<p class="font-bold">Siklus Audit Ditutup:</p>
						<p class="mt-1">Pencatatan data audit fisik ini telah selesai dan disinkronisasikan ke sistem inventory stock utama. Seluruh selisih jumlah telah diubah secara otomatis dan dicatat dalam riwayat mutasi sebagai penyesuaian opname.</p>
					</div>
					{{end}}
				</div>

				<!-- Details Table Container -->
				<div class="bg-white rounded-lg shadow border border-slate-200 overflow-hidden">
					<div class="p-6 border-b border-slate-100 flex justify-between items-center bg-slate-50">
						<h3 class="text-base font-bold text-slate-800">Daftar Slot Bin & Rincian Barang</h3>
						<span class="text-xs text-slate-500 font-medium">Total: {{len .Details}} item tercatat</span>
					</div>

					<div class="overflow-x-auto">
						<table class="min-w-full table-auto">
							<thead>
								<tr class="bg-slate-100 border-b text-left">
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase">Kode Bin</th>
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase">SKU</th>
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase">Nama Barang</th>
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase text-center">Unit</th>
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase text-right">Stok Sistem</th>
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase text-center">Jumlah Fisik (Audit)</th>
									<th class="px-6 py-3 text-xs font-semibold text-slate-600 uppercase text-right">Selisih (Discrepancy)</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-200">
								{{range .Details}}
								<tr class="hover:bg-slate-50">
									<td class="px-6 py-4 text-sm font-semibold text-slate-700">{{.KodeBin}}</td>
									<td class="px-6 py-4 text-sm font-mono text-slate-600">{{.SKU}}</td>
									<td class="px-6 py-4 text-sm text-slate-800">{{.ItemNama}}</td>
									<td class="px-6 py-4 text-sm text-slate-500 text-center">{{.Unit}}</td>
									<td class="px-6 py-4 text-sm text-slate-700 text-right font-medium">{{.QtySistem}}</td>
									<td class="px-6 py-4 text-sm text-center">
										{{if isDraft $.Opname.Status}}
										<input type="number" 
											   name="qty_fisik" 
											   value="{{.QtyFisik}}" 
											   min="0"
											   hx-post="/opname/verify?detail_id={{.ID}}"
											   hx-trigger="change, keyup delay:500ms" 
											   hx-target="#selisih-{{.ID}}" 
											   class="w-24 px-3 py-1.5 border border-slate-300 rounded text-center text-sm font-bold bg-slate-50 focus:bg-white focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition">
										{{else}}
										<span class="text-sm font-bold text-slate-700">{{.QtyFisik}}</span>
										{{end}}
									</td>
									<td class="px-6 py-4 text-sm text-right" id="selisih-{{.ID}}">
										<span class="{{getDiscrepancyColor .Selisih}}">{{formatSelisih .Selisih}}</span>
									</td>
								</tr>
								{{else}}
								<tr>
									<td colspan="7" class="px-6 py-10 text-sm text-center text-slate-505">Tidak ada barang terdaftar di gudang ini untuk di-opname</td>
								</tr>
								{{end}}
							</tbody>
						</table>
					</div>
				</div>
			</main>
		</div>
	</div>
</body>
</html>`
