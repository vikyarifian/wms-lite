package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"wms-lite/internal/service"
)

const sessionSecret = "corporate-secret-key-2022-wms-lite"

