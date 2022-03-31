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

