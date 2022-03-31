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

