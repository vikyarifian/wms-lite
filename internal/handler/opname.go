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

