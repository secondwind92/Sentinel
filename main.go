package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Sample struct {
	At      time.Time `json:"at"`
	Latency int64     `json:"latency"`
	Status  string    `json:"status"`
	Code    int       `json:"code"`
}
type Monitor struct {
	Name      string    `json:"name"`
	Interval  int       `json:"interval"`
	Paused    bool      `json:"paused"`
	Code      int       `json:"code"`
	History   []Sample  `json:"history"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	Latency   int64     `json:"latency"`
	Checked   time.Time `json:"checked"`
	Checks    int       `json:"checks"`
	Success   int       `json:"success"`
	TLSExpiry string    `json:"tlsExpiry"`
}

var mu sync.Mutex
var monitors = map[string]Monitor{}

func publicIP(ip net.IP) bool {
	for _, block := range []string{"100.64.0.0/10", "192.0.0.0/24", "198.18.0.0/15", "192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "2001:db8::/32", "64:ff9b::/96", "2002::/16"} {
		_, n, _ := net.ParseCIDR(block)
		if n.Contains(ip) {
			return false
		}
	}
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast()
}
func valid(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && strings.Count(raw, "://") == 1 && u.Fragment == "" && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil && (u.Port() == "" || u.Port() == "80" || u.Port() == "443")
}

var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(r *http.Request, v []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
	h, p, e := net.SplitHostPort(addr)
	if e != nil {
		return nil, e
	}
	ips, e := net.DefaultResolver.LookupIPAddr(ctx, h)
	if e != nil {
		return nil, e
	}
	for _, ip := range ips {
		if publicIP(ip.IP) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), p))
		}
	}
	return nil, fmt.Errorf("non-public destination")
}}}

func check(raw string) {
	start := time.Now()
	r, e := client.Get(raw)
	status := "down"
	expiry := ""
	code := 0
	if e == nil {
		r.Body.Close()
		code = r.StatusCode
		if r.StatusCode >= 200 && r.StatusCode < 400 {
			status = "up"
		}
		if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
			expiry = r.TLS.PeerCertificates[0].NotAfter.Format(time.RFC3339)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	m, ok := monitors[raw]
	if !ok || m.Paused {
		return
	}
	m.Status = status
	m.Latency = time.Since(start).Milliseconds()
	m.Checked = time.Now().UTC()
	m.Checks++
	if status == "up" {
		m.Success++
	}
	m.TLSExpiry = expiry
	m.Code = code
	m.History = append(m.History, Sample{m.Checked, m.Latency, status, code})
	if len(m.History) > 500 {
		m.History = m.History[len(m.History)-500:]
	}
	old := monitors[raw]
	monitors[raw] = m
	if err := save(); err != nil {
		monitors[raw] = old
		log.Print(err)
	}
}
func api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	mu.Lock()
	defer mu.Unlock()
	switch r.Method {
	case "GET":
		a := []Monitor{}
		for _, m := range monitors {
			a = append(a, m)
		}
		sort.Slice(a, func(i, j int) bool { return a[i].URL < a[j].URL })
		json.NewEncoder(w).Encode(a)
	case "POST":
		var m Monitor
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&m) != nil || !valid(m.URL) {
			http.Error(w, "Invalid HTTP(S) URL", 400)
			return
		}
		if _, ok := monitors[m.URL]; ok {
			http.Error(w, "Already exists", 409)
			return
		}
		if len(monitors) >= 50 {
			http.Error(w, "Monitor limit reached", 400)
			return
		}
		monitors[m.URL] = Monitor{URL: m.URL, Name: m.Name, Interval: interval(m.Interval), Status: "pending"}
		if err := save(); err != nil {
			delete(monitors, m.URL)
			http.Error(w, "Storage unavailable", 503)
			return
		}
		w.WriteHeader(201)
	case "PATCH":
		var input Monitor
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
			http.Error(w, "Invalid input", 400)
			return
		}
		m, ok := monitors[input.URL]
		if !ok {
			http.NotFound(w, r)
			return
		}
		old := m
		m.Name = input.Name
		m.Interval = interval(input.Interval)
		m.Paused = input.Paused
		monitors[input.URL] = m
		if err := save(); err != nil {
			monitors[input.URL] = old
			http.Error(w, "Storage unavailable", 503)
			return
		}
		w.WriteHeader(204)
	case "DELETE":
		key := r.URL.Query().Get("url")
		old, exists := monitors[key]
		delete(monitors, key)
		if err := save(); err != nil {
			if exists {
				monitors[key] = old
			}
			http.Error(w, "Storage unavailable", 503)
			return
		}
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}
func interval(n int) int {
	if n < 15 {
		return 30
	}
	if n > 3600 {
		return 3600
	}
	return n
}
func main() {
	if len(password()) < 12 {
		log.Fatal("Set SENTINEL_PASSWORD to at least 12 characters")
	}
	http.HandleFunc("/api/export.csv", exportCSV)
	if err := openStorage(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	go func() {
		for {
			mu.Lock()
			urls := []string{}
			for u, m := range monitors {
				if !m.Paused && time.Since(m.Checked) >= time.Duration(interval(m.Interval))*time.Second {
					urls = append(urls, u)
				}
			}
			mu.Unlock()
			var wg sync.WaitGroup
			sem := make(chan struct{}, 5)
			for _, u := range urls {
				wg.Add(1)
				go func(u string) { defer wg.Done(); sem <- struct{}{}; defer func() { <-sem }(); check(u) }(u)
			}
			wg.Wait()
			time.Sleep(2 * time.Second)
		}
	}()
	http.HandleFunc("/api/monitors", api)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if db.PingContext(ctx) != nil {
			http.Error(w, "database unavailable", 503)
			return
		}
		w.Write([]byte("ok"))
	})
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		for _, m := range monitors {
			fmt.Fprintf(w, "sentinel_checks_total{url=%s} %d\n", strconv.Quote(m.URL), m.Checks)
		}
	})
	http.Handle("/", http.FileServer(http.Dir("web")))
	log.Fatal((&http.Server{Addr: ":8080", Handler: protect(http.DefaultServeMux, password()), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}).ListenAndServe())
}
