package main

import (
	"crypto/subtle"
	"encoding/csv"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func protect(next http.Handler, password string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || subtle.ConstantTimeCompare([]byte(pass), []byte(password)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Sentinel"`)
			http.Error(w, "Authentication required", 401)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			origin := r.Header.Get("Origin")
			if (origin != "" && origin != "http://"+r.Host && origin != "https://"+r.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				http.Error(w, "Cross-origin request denied", 403)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
func password() string { return strings.TrimSpace(os.Getenv("SENTINEL_PASSWORD")) }
func exportCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="sentinel-monitors.csv"`)
	c := csv.NewWriter(w)
	defer c.Flush()
	c.Write([]string{"name", "url", "status", "latency_ms", "checks", "success", "http_code", "tls_expiry"})
	mu.Lock()
	defer mu.Unlock()
	for _, m := range monitors {
		c.Write([]string{safeCSV(m.Name), safeCSV(m.URL), m.Status, strconv.FormatInt(m.Latency, 10), strconv.Itoa(m.Checks), strconv.Itoa(m.Success), strconv.Itoa(m.Code), m.TLSExpiry})
	}
}
func safeCSV(s string) string {
	t := strings.TrimSpace(s)
	if t != "" && strings.ContainsRune("=+-@", rune(t[0])) {
		return "'" + s
	}
	return s
}
