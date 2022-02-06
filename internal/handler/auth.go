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

func signSession(username string) string {
	h := hmac.New(sha256.New, []byte(sessionSecret))
	h.Write([]byte(username))
	signature := hex.EncodeToString(h.Sum(nil))
	return username + "." + signature
}

