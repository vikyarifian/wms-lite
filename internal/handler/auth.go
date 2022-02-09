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

func verifySession(signedValue string) (string, bool) {
	parts := strings.SplitN(signedValue, ".", 2)
	if len(parts) != 2 {
		return "", false
	}
	username, signature := parts[0], parts[1]
	h := hmac.New(sha256.New, []byte(sessionSecret))
	h.Write([]byte(username))
	expectedSig := hex.EncodeToString(h.Sum(nil))
	if signature == expectedSig {
		return username, true
	}
	return "", false
}

// Handler orchestrates template rendering and handles corporate operational forms.
type Handler struct {
	svc *service.Service
}

// NewHandler returns a new Handler controller instance.
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// GetSessionOperator parses incoming requests and returns the authenticated user's name.
func (h *Handler) GetSessionOperator(r *http.Request) (string, error) {
	cookie, err := r.Cookie("session_operator")
	if err != nil {
		return "", err
	}
	username, ok := verifySession(cookie.Value)
	if !ok {
		return "", fmt.Errorf("invalid session signature")
	}
	return username, nil
}

// Login handles both rendering the login page and session cookie establishment.
