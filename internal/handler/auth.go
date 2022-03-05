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
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// If already authenticated, redirect operator to primary dashboard
		if op, err := h.GetSessionOperator(r); err == nil && op != "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		tmpl, err := template.ParseFiles("web/templates/login.html")
		if err != nil {
			log.Printf("Warning: login template missing, fallback raw form executed. Error: %v", err)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(`
				<!DOCTYPE html>
				<html lang="id">
				<head>
					<meta charset="UTF-8">
					<title>Login - WMS Lite</title>
					<script src="https://cdn.tailwindcss.com"></script>
				</head>
				<body class="bg-slate-100 flex items-center justify-center h-screen">
					<div class="bg-white p-8 rounded shadow-md w-96">
						<h2 class="text-2xl font-bold mb-6 text-center text-slate-800">WMS Lite Login</h2>
						<form action="/login" method="POST" class="space-y-4">
							<div>
								<label class="block text-sm font-medium text-slate-700">Username</label>
								<input type="text" name="username" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2 border">
							</div>
							<div>
								<label class="block text-sm font-medium text-slate-700">Password</label>
								<input type="password" name="password" required class="mt-1 block w-full rounded border-slate-300 shadow-sm p-2 border">
							</div>
							<button type="submit" class="w-full py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700">
								Masuk
							</button>
						</form>
					</div>
				</body>
				</html>
			`))
			return
		}

		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		operator, err := h.svc.AuthenticateOperator(username, password)
		if err != nil {
			tmpl, renderErr := template.ParseFiles("web/templates/login.html")
			if renderErr != nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Write([]byte(fmt.Sprintf(`
					<div class="p-4 bg-red-100 text-red-700 border border-red-400 rounded-md m-4">
						<p class="font-semibold">Login Gagal</p>
						<p class="text-sm">%s</p>
						<a href="/login" class="text-blue-600 underline text-sm mt-2 block">Coba Kembali</a>
					</div>
				`, err.Error())))
				return
			}

			data := map[string]interface{}{
				"Error": err.Error(),
			}
			_ = tmpl.Execute(w, data)
			return
		}

		cookie := &http.Cookie{
			Name:     "session_operator",
			Value:    signSession(operator),
			Path:     "/",
			Expires:  time.Now().Add(8 * time.Hour),
			HttpOnly: true,
		}
		http.SetCookie(w, cookie)

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// Logout terminates the current operator session and redirects to the login form.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie := &http.Cookie{
		Name:     "session_operator",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
