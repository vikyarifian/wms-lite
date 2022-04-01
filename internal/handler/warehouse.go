package handler

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"wms-lite/internal/repository"
	"wms-lite/internal/service"
)

// Warehouses handles visual warehouse list, detailed rack maps, and individual bin inspections.
func (h *Handler) Warehouses(w http.ResponseWriter, r *http.Request) {
	operator, err := h.GetSessionOperator(r)
	if err != nil || operator == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Check if printable label view is requested
	printType := r.URL.Query().Get("print")
	if printType == "bin" {
		binIDStr := r.URL.Query().Get("bin_id")
		binID, err := strconv.Atoi(binIDStr)
		if err != nil {
			http.Error(w, "Invalid Bin ID", http.StatusBadRequest)
			return
		}
		h.renderPrintableBinLabel(w, binID)
		return
	}

	// Check if single bin inventory breakdown is requested (supports HTMX modal injection)
	binIDStr := r.URL.Query().Get("bin_id")
	if binIDStr != "" {
		binID, err := strconv.Atoi(binIDStr)
		if err != nil {
			http.Error(w, "Invalid Bin ID", http.StatusBadRequest)
			return
		}
		h.renderBinDetail(w, r, binID)
		return
	}

	// Check if individual warehouse visual mapping is requested
	whIDStr := r.URL.Query().Get("id")
	if whIDStr != "" {
		whID, err := strconv.Atoi(whIDStr)
		if err != nil {
			http.Error(w, "Invalid Warehouse ID", http.StatusBadRequest)
			return
		}
		h.renderWarehouseDetail(w, r, whID, operator)
		return
	}

	h.renderWarehouseList(w, r, operator)
}

func (h *Handler) renderWarehouseList(w http.ResponseWriter, r *http.Request, operator string) {
	summaries, err := h.svc.GetWarehouseCapacitySummaries()
	if err != nil {
		http.Error(w, "Failed to load warehouse summaries: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/warehouse_list.html")
	if err != nil {
		log.Printf("Warning: warehouse_list template missing, fallback raw HTML executed. Error: %v", err)
		fallbackWarehouseListHTML(w, summaries, operator)
		return
	}

	data := map[string]interface{}{
		"Summaries": summaries,
		"Operator":  operator,
	}
	_ = tmpl.Execute(w, data)
}

func (h *Handler) renderWarehouseDetail(w http.ResponseWriter, r *http.Request, whID int, operator string) {
	layout, err := h.svc.GetWarehouseVisualLayout(whID)
	if err != nil {
		http.Error(w, "Failed to load warehouse layout: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/warehouse_detail.html")
	if err != nil {
		log.Printf("Warning: warehouse_detail template missing, fallback raw HTML executed. Error: %v", err)
		fallbackWarehouseDetailHTML(w, layout, operator)
		return
	}

	data := map[string]interface{}{
		"Layout":   layout,
		"Operator": operator,
	}
	_ = tmpl.Execute(w, data)
}

func (h *Handler) renderBinDetail(w http.ResponseWriter, r *http.Request, binID int) {
	labelData, err := h.svc.GetBinLabelData(binID)
	if err != nil {
		http.Error(w, "Failed to load bin metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	stocks, err := h.svc.GetInventoryByBin(binID)
	if err != nil {
		http.Error(w, "Failed to load bin inventory: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/bin_detail.html")
	if err != nil {
		log.Printf("Warning: bin_detail template missing, fallback raw HTML executed. Error: %v", err)
		fallbackBinDetailHTML(w, labelData, stocks)
		return
	}

	data := map[string]interface{}{
		"Bin":    labelData,
		"Stocks": stocks,
	}
	_ = tmpl.Execute(w, data)
}

func (h *Handler) renderPrintableBinLabel(w http.ResponseWriter, binID int) {
	labelData, err := h.svc.GetBinLabelData(binID)
	if err != nil {
		http.Error(w, "Failed to load bin label data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/bin_label.html")
	if err != nil {
		log.Printf("Warning: bin_label template missing, fallback printable tag executed. Error: %v", err)
		fallbackBinLabelHTML(w, labelData)
		return
	}

	_ = tmpl.Execute(w, labelData)
}

func fallbackWarehouseListHTML(w http.ResponseWriter, summaries []repository.WarehouseCapacitySummary, operator string) {
	t, err := template.New("warehouse_list").Funcs(template.FuncMap{
		"percent": func(used, total float64) string {
			if total <= 0 {
				return "0.0"
			}
			pct := (used / total) * 100.0
			return fmt.Sprintf("%.1f", pct)
		},
	}).Parse(warehouseListFallbackTemplate)
	if err != nil {
		http.Error(w, "Failed to parse fallback template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Summaries": summaries,
		"Operator":  operator,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = t.Execute(w, data)
}

func fallbackWarehouseDetailHTML(w http.ResponseWriter, layout *service.WarehouseVisualLayout, operator string) {
	t, err := template.New("warehouse_detail").Funcs(template.FuncMap{
		"percentDisplay": func(pct float64) string {
			if pct > 100.0 {
				return "100.0"
			}
			return fmt.Sprintf("%.1f", pct)
		},
	}).Parse(warehouseDetailFallbackTemplate)
	if err != nil {
		http.Error(w, "Failed to parse fallback template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Layout":   layout,
		"Operator": operator,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = t.Execute(w, data)
}

func fallbackBinDetailHTML(w http.ResponseWriter, bin *repository.BinLabelData, stocks []repository.BinInventoryStock) {
	t, err := template.New("bin_detail").Parse(binDetailFallbackTemplate)
	if err != nil {
		http.Error(w, "Failed to parse fallback template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Bin":    bin,
		"Stocks": stocks,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = t.Execute(w, data)
}

func fallbackBinLabelHTML(w http.ResponseWriter, labelData *repository.BinLabelData) {
	t, err := template.New("bin_label").Funcs(template.FuncMap{
		"currentTimeString": func() string {
			return time.Now().In(time.Local).Format("02-01-2006 15:04:05 WIB")
		},
	}).Parse(binLabelFallbackTemplate)
	if err != nil {
		http.Error(w, "Failed to parse fallback template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = t.Execute(w, labelData)
}

const warehouseListFallbackTemplate = `<!DOCTYPE html>
<html lang="id">
<head>
	<meta charset="UTF-8">
	<title>Visualisasi Gudang - WMS Lite</title>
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
				<a href="/warehouses" class="flex items-center space-x-2 p-2 rounded-md bg-blue-50 text-blue-700 font-medium transition">Visualisasi Gudang</a>
				<a href="/receiving" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Inbound (Receiving)</a>
				<a href="/issuing/fifo-suggestion" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Outbound (FIFO Picking)</a>
				<a href="/transfers" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Mutasi Antar Gudang</a>
				<a href="/opname" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Stock Opname</a>
				<a href="/stock/search" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Pencarian Stok</a>
				<a href="/reports/mutasi" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Laporan Harian</a>
			</nav>

			<!-- Content Window -->
			<main class="flex-1 p-8">
				<div class="mb-6">
					<h2 class="text-2xl font-bold text-slate-800">Daftar Gudang Cabang & Pusat</h2>
					<p class="text-slate-600 text-sm mt-1">Pilih gudang untuk melihat pemetaan rak, bin, dan visualisasi kapasitas terpakai secara real-time.</p>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
					{{range .Summaries}}
					<div class="bg-white rounded-lg shadow border border-slate-200 p-6 flex flex-col justify-between">
						<div>
							<div class="flex justify-between items-start">
								<h3 class="text-lg font-bold text-slate-800">{{.WarehouseNama}}</h3>
								<span class="bg-blue-100 text-blue-800 text-xs font-semibold px-2.5 py-1 rounded">ID: #{{.WarehouseID}}</span>
							</div>
							<div class="grid grid-cols-2 gap-4 my-4 text-sm text-slate-600">
								<div>
									<p class="text-xs text-slate-400">Total Rak</p>
									<p class="font-semibold text-slate-800">{{.TotalRacks}} Rak</p>
								</div>
								<div>
									<p class="text-xs text-slate-400">Total Bin (Slot)</p>
									<p class="font-semibold text-slate-800">{{.TotalBins}} Bin</p>
								</div>
								<div>
									<p class="text-xs text-slate-400">Kapasitas Maksimal</p>
									<p class="font-semibold text-slate-800">{{printf "%.2f" .TotalVolume}} m³</p>
								</div>
								<div>
									<p class="text-xs text-slate-400">Kapasitas Terisi</p>
									<p class="font-semibold text-slate-800">{{printf "%.2f" .UsedVolume}} m³</p>
								</div>
							</div>

							<!-- Progress bar for volume usage -->
							<div class="mt-4">
								<div class="flex justify-between text-xs font-semibold text-slate-500 mb-1">
									<span>Utilisasi Volume</span>
									<span>{{percent .UsedVolume .TotalVolume}}%</span>
								</div>
								<div class="w-full bg-slate-200 rounded-full h-2.5">
									<div class="bg-blue-600 h-2.5 rounded-full" style="width: {{percent .UsedVolume .TotalVolume}}%"></div>
								</div>
							</div>
						</div>

						<div class="mt-6">
							<a href="/warehouses?id={{.WarehouseID}}" class="block w-full text-center bg-blue-600 hover:bg-blue-700 text-white font-semibold py-2 rounded shadow text-sm transition">
								Buka Visualisasi Rak & Bin &rarr;
							</a>
						</div>
					</div>
					{{else}}
					<div class="bg-white rounded-lg shadow border border-slate-200 p-8 text-center text-slate-505 col-span-2">
						Tidak ada gudang yang terdaftar di dalam sistem.
					</div>
					{{end}}
				</div>
			</main>
		</div>
	</div>
</body>
</html>`

const warehouseDetailFallbackTemplate = `<!DOCTYPE html>
<html lang="id">
<head>
	<meta charset="UTF-8">
	<title>{{.Layout.Nama}} - WMS Lite</title>
	<script src="https://cdn.tailwindcss.com"></script>
	<script src="https://unpkg.com/htmx.org@1.7.0"></script>
	<script defer src="https://unpkg.com/alpinejs@3.x.x/dist/cdn.min.js"></script>
</head>
<body class="bg-slate-100 font-sans" x-data="{ activeBinID: null, showModal: false }">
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
				<a href="/warehouses" class="flex items-center space-x-2 p-2 rounded-md bg-blue-50 text-blue-700 font-medium transition">Visualisasi Gudang</a>
				<a href="/receiving" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Inbound (Receiving)</a>
				<a href="/issuing/fifo-suggestion" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Outbound (FIFO Picking)</a>
				<a href="/transfers" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Mutasi Antar Gudang</a>
				<a href="/opname" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Stock Opname</a>
				<a href="/stock/search" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Pencarian Stok</a>
				<a href="/reports/mutasi" class="flex items-center space-x-2 p-2 rounded-md hover:bg-slate-100 text-slate-700 transition">Laporan Harian</a>
			</nav>

			<!-- Content Window -->
			<main class="flex-1 p-8">
				<div class="mb-6 flex flex-col md:flex-row justify-between items-start md:items-center">
					<div>
						<a href="/warehouses" class="text-blue-600 hover:text-blue-800 text-sm font-semibold flex items-center space-x-1 mb-2">
							<span>&larr; Kembali ke Daftar Gudang</span>
						</a>
						<h2 class="text-2xl font-bold text-slate-800">{{.Layout.Nama}}</h2>
						<p class="text-slate-600 text-sm mt-1">{{.Layout.Lokasi}}</p>
					</div>
					<div class="bg-white border border-slate-200 rounded-lg p-4 shadow-sm mt-4 md:mt-0 text-sm text-slate-600">
						<div>Rata-rata Utilisasi: <strong class="text-blue-600">{{printf "%.1f" .Layout.AverageUsage}}%</strong></div>
						<div>Total Rak: <strong>{{.Layout.TotalRacks}}</strong> | Total Bin: <strong>{{.Layout.TotalBins}}</strong></div>
					</div>
				</div>

				<!-- Visual Legend -->
				<div class="bg-white border border-slate-200 rounded-lg p-4 mb-8 flex flex-wrap gap-6 text-xs text-slate-600 items-center shadow-sm">
					<span class="font-semibold uppercase tracking-wider text-slate-400">Legend Volume:</span>
					<div class="flex items-center space-x-2">
						<span class="inline-block w-4 h-4 bg-slate-100 border border-slate-300 rounded"></span>
						<span>Kosong (0%)</span>
					</div>
					<div class="flex items-center space-x-2">
						<span class="inline-block w-4 h-4 bg-green-100 border border-green-400 rounded"></span>
						<span>Aman (1% - 30%)</span>
					</div>
					<div class="flex items-center space-x-2">
						<span class="inline-block w-4 h-4 bg-yellow-100 border border-yellow-400 rounded"></span>
						<span>Medium (31% - 75%)</span>
					</div>
					<div class="flex items-center space-x-2">
						<span class="inline-block w-4 h-4 bg-orange-100 border border-orange-400 rounded"></span>
						<span>Hampir Penuh (76% - 100%)</span>
					</div>
					<div class="flex items-center space-x-2">
						<span class="inline-block w-4 h-4 bg-red-100 border border-red-500 rounded animate-pulse"></span>
						<span>Overload (&gt;100%)</span>
					</div>
				</div>

				<!-- Visual Racks Grid -->
				<div class="space-y-8">
					{{range .Layout.Racks}}
					<div class="bg-white rounded-lg shadow border border-slate-200 overflow-hidden">
						<!-- Rack Header -->
						<div class="bg-slate-50 border-b border-slate-200 px-6 py-4 flex flex-col sm:flex-row justify-between items-start sm:items-center">
							<div>
								<h3 class="text-lg font-bold text-slate-800">{{.KodeRak}}</h3>
								<p class="text-xs text-slate-500 mt-0.5">Zona Lokasi: <span class="bg-slate-200 text-slate-700 px-2 py-0.5 rounded font-semibold">{{.Zona}}</span></p>
							</div>
							<span class="text-xs text-slate-400 font-medium mt-2 sm:mt-0">{{len .Bins}} Bin Slots Terpetakan</span>
						</div>

						<!-- Bins Layout Grid -->
						<div class="p-6 grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-4">
							{{range .Bins}}
							<button type="button"
									hx-get="/warehouses?bin_id={{.BinID}}"
									hx-target="#bin-modal-content"
									@click="showModal = true; activeBinID = {{.BinID}}"
									class="p-4 rounded-lg border text-left flex flex-col justify-between h-32 cursor-pointer transition hover:scale-105 hover:shadow-md outline-none {{.ColorClass}}">
								<div>
									<div class="font-bold text-sm tracking-wide">{{.KodeBin}}</div>
									<div class="text-[10px] uppercase opacity-75 mt-0.5">{{.Status}}</div>
								</div>
								
								<div class="w-full mt-4">
									<div class="flex justify-between text-[10px] font-semibold mb-0.5">
										<span>Cap: {{printf "%.1f" .VolumeTerisiM3}}/{{printf "%.1f" .VolumeMaksM3}} m³</span>
										<span>{{printf "%.0f" .Percentage}}%</span>
									</div>
									<div class="w-full bg-black/10 rounded-full h-1.5">
										<div class="bg-current h-1.5 rounded-full" style="width: {{percentDisplay .Percentage}}%"></div>
									</div>
								</div>
							</button>
							{{else}}
							<div class="col-span-full py-4 text-center text-sm text-slate-400">Tidak ada bin dalam rak ini.</div>
							{{end}}
						</div>
					</div>
					{{else}}
					<div class="bg-white rounded-lg shadow border border-slate-200 p-8 text-center text-slate-500">
						Tidak ada rak terpetakan pada gudang ini.
					</div>
					{{end}}
				</div>
			</main>
		</div>
	</div>

	<!-- Bin Detail AlpineJS Modal -->
	<div x-show="showModal" 
		 class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-sm"
		 x-transition:enter="transition ease-out duration-200"
		 x-transition:enter-start="opacity-0"
		 x-transition:enter-end="opacity-100"
		 x-transition:leave="transition ease-in duration-150"
		 x-transition:leave-start="opacity-100"
		 x-transition:leave-end="opacity-0"
		 @keydown.escape.window="showModal = false"
		 style="display: none;">
		
		<div class="bg-white rounded-xl shadow-2xl border border-slate-200 max-w-2xl w-full overflow-hidden"
			 @click.away="showModal = false">
			<div class="p-6 border-b border-slate-100 flex justify-between items-center bg-slate-50">
				<h3 class="text-lg font-bold text-slate-800">Detail Isi Slot Bin</h3>
				<button @click="showModal = false" class="text-slate-400 hover:text-slate-600 transition outline-none text-2xl font-semibold">&times;</button>
			</div>
			
			<div class="p-6" id="bin-modal-content">
				<div class="flex justify-center items-center py-8">
					<div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
					<span class="ml-3 text-sm text-slate-500 font-medium">Memuat rincian stok bin...</span>
				</div>
			</div>
			
			<div class="p-4 bg-slate-50 border-t border-slate-100 flex justify-end space-x-2">
				<button @click="showModal = false" class="bg-slate-200 hover:bg-slate-300 text-slate-700 px-4 py-2 rounded font-semibold text-sm transition outline-none">
					Tutup
				</button>
			</div>
		</div>
	</div>
</body>
</html>`

const binDetailFallbackTemplate = `<div class="space-y-6">
	<!-- Bin Header Metadata -->
	<div class="bg-blue-50 border border-blue-100 rounded-lg p-4 grid grid-cols-2 gap-4 text-sm text-slate-700">
		<div>
			<p class="text-xs text-slate-400 uppercase font-semibold">Gudang</p>
			<p class="font-bold text-slate-800">{{.Bin.WarehouseNama}}</p>
		</div>
		<div>
			<p class="text-xs text-slate-400 uppercase font-semibold">Lokasi Gudang</p>
			<p class="font-medium">{{.Bin.WarehouseLokasi}}</p>
		</div>
		<div>
			<p class="text-xs text-slate-400 uppercase font-semibold">Kode Rak / Zona</p>
			<p class="font-medium"><strong>{{.Bin.KodeRak}}</strong> ({{.Bin.Zona}})</p>
		</div>
		<div>
			<p class="text-xs text-slate-400 uppercase font-semibold">Kode Bin</p>
			<p class="font-bold text-blue-700 text-base">{{.Bin.KodeBin}}</p>
		</div>
		<div class="col-span-2 pt-2 border-t border-blue-200 flex justify-between items-center">
			<div>
				Utilisasi Volume: <strong>{{printf "%.2f" .Bin.VolumeTerisiM3}} m³</strong> dari total <strong>{{printf "%.2f" .Bin.VolumeMaksM3}} m³</strong>
			</div>
			<a href="/warehouses?print=bin&bin_id={{.Bin.BinID}}" target="_blank" class="bg-blue-600 hover:bg-blue-700 text-white font-bold text-xs px-3 py-1.5 rounded shadow flex items-center space-x-1 transition">
				<svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 17h2a2 2 0 002-2v-4a2 2 0 00-2-2H5a2 2 0 00-2 2v4a2 2 0 002 2h2m2 4h6a2 2 0 002-2v-4a2 2 0 00-2-2H9a2 2 0 00-2 2v4a2 2 0 002 2zm8-12V5a2 2 0 00-2-2H9a2 2 0 00-2 2v4h10z" />
				</svg>
				<span>Cetak Label Bin</span>
			</a>
		</div>
	</div>

	<!-- Inventory List inside Bin -->
	<div>
		<h4 class="text-sm font-bold text-slate-800 mb-3 uppercase tracking-wider">Daftar Barang dalam Bin</h4>
		<div class="border border-slate-200 rounded-lg overflow-hidden">
			<table class="min-w-full table-auto">
				<thead>
					<tr class="bg-slate-50 border-b text-left">
						<th class="px-4 py-2 text-xs font-semibold text-slate-500 uppercase">SKU</th>
						<th class="px-4 py-2 text-xs font-semibold text-slate-500 uppercase">Nama Barang</th>
						<th class="px-4 py-2 text-xs font-semibold text-slate-500 uppercase">Batch No</th>
						<th class="px-4 py-2 text-xs font-semibold text-slate-500 uppercase text-center">Status</th>
						<th class="px-4 py-2 text-xs font-semibold text-slate-500 uppercase text-right">Quantity</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 text-sm">
					{{range .Stocks}}
					<tr class="hover:bg-slate-50">
						<td class="px-4 py-2.5 font-mono text-xs text-slate-600 font-bold">{{.SKU}}</td>
						<td class="px-4 py-2.5 text-slate-800">{{.Nama}}</td>
						<td class="px-4 py-2.5 font-mono text-xs text-slate-500">{{.BatchNo}}</td>
						<td class="px-4 py-2.5 text-center">
							{{if eq .Status "available"}}
							<span class="px-2 py-0.5 text-[10px] font-bold rounded-full bg-green-100 text-green-800">AVAILABLE</span>
							{{else if eq .Status "damaged"}}
							<span class="px-2 py-0.5 text-[10px] font-bold rounded-full bg-red-100 text-red-800">DAMAGED</span>
							{{else}}
							<span class="px-2 py-0.5 text-[10px] font-bold rounded-full bg-yellow-100 text-yellow-800">QUARANTINE</span>
							{{end}}
						</td>
						<td class="px-4 py-2.5 text-right font-bold text-slate-700">{{.Qty}} {{.Unit}}</td>
					</tr>
					{{else}}
					<tr>
						<td colspan="5" class="px-4 py-8 text-center text-slate-400 text-xs">Bin kosong (tidak ada persediaan barang tersimpan)</td>
					</tr>
					{{end}}
				</tbody>
							</table>
		</div>
	</div>
</div>`

const binLabelFallbackTemplate = `<!DOCTYPE html>
<html lang="id">
<head>
	<meta charset="UTF-8">
	<title>Label Bin - {{.KodeBin}}</title>
	<script src="https://cdn.tailwindcss.com"></script>
	<style>
		@media print {
			body {
				background: white;
				color: black;
			}
			.no-print {
				display: none;
			}
			.print-card {
				border: 2px solid black !important;
				box-shadow: none !important;
				margin: 0 !important;
			}
		}
	</style>
</head>
<body class="bg-slate-100 font-sans p-6">
	<div class="max-w-md mx-auto">
		<!-- Non printable print instructions -->
		<div class="no-print bg-amber-50 border border-amber-200 rounded p-4 mb-6 text-sm text-amber-800 flex justify-between items-center">
			<span>Klik tombol cetak atau gunakan shortcut browser (Ctrl+P) untuk mencetak label fisik rak bin ini.</span>
			<button onclick="window.print()" class="bg-blue-600 hover:bg-blue-700 text-white font-bold px-3 py-1.5 rounded shadow text-xs">
				Cetak Sekarang
			</button>
		</div>

		<!-- Printable Card -->
		<div class="print-card bg-white border-2 border-slate-800 rounded-xl p-8 shadow-md text-center space-y-6">
			<div>
				<h2 class="text-xs uppercase tracking-widest font-extrabold text-slate-400">WMS Lite Inventory Tracking System</h2>
				<p class="text-sm font-bold text-slate-600 mt-1">{{.WarehouseNama}}</p>
			</div>

			<hr class="border-slate-300">

			<!-- Huge Identifier -->
			<div class="py-4">
				<p class="text-xs uppercase tracking-widest font-bold text-slate-500">KODE BIN</p>
				<h1 class="text-5xl font-black text-slate-900 tracking-wider mt-1">{{.KodeBin}}</h1>
			</div>

			<hr class="border-slate-300">

			<div class="grid grid-cols-2 gap-4 text-left text-sm text-slate-700">
				<div>
					<p class="text-xs uppercase text-slate-400 font-bold">Rak Gudang</p>
					<p class="font-extrabold text-slate-800 text-lg mt-0.5">{{.KodeRak}}</p>
				</div>
				<div>
					<p class="text-xs uppercase text-slate-400 font-bold">Zona Alokasi</p>
					<p class="font-extrabold text-slate-800 text-lg mt-0.5">{{.Zona}}</p>
				</div>
				<div>
					<p class="text-xs uppercase text-slate-400 font-bold">Kapasitas Maksimal</p>
					<p class="font-semibold text-slate-700 mt-0.5">{{printf "%.2f" .VolumeMaksM3}} m³</p>
				</div>
				<div>
					<p class="text-xs uppercase text-slate-400 font-bold">Lokasi Gudang</p>
					<p class="font-semibold text-slate-700 mt-0.5 text-xs">{{.WarehouseLokasi}}</p>
				</div>
			</div>

			<div class="pt-6 text-[10px] text-slate-400 text-center font-mono">
				Generated on: {{currentTimeString}}
			</div>
		</div>
	</div>
</body>
</html>`
