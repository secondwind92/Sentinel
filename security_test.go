package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProtection(t *testing.T) {
	h := protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }), "long-test-password")
	for _, x := range []struct {
		path, method, origin string
		auth                 bool
		want                 int
	}{{"/api/monitors", "GET", "", false, 401}, {"/health", "GET", "", false, 204}, {"/api/monitors", "GET", "", true, 204}, {"/api/monitors", "POST", "https://evil.example", true, 403}} {
		r := httptest.NewRequest(x.method, "http://localhost"+x.path, nil)
		if x.auth {
			r.SetBasicAuth("admin", "long-test-password")
		}
		r.Header.Set("Origin", x.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != x.want {
			t.Fatalf("got %d want %d", w.Code, x.want)
		}
	}
}
func TestCSVFormula(t *testing.T) {
	if safeCSV("=1+1") != "'=1+1" {
		t.Fatal("formula not escaped")
	}
}
