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

