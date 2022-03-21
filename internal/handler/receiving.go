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

