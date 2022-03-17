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
