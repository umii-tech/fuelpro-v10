//go:build serve

// Serve the Pump-Nigran frontend and API against a local PostgreSQL for browser testing.
package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	handler "fuelpro/pkg/routes"
)

func main() {
	dir := os.Args[1]
	mux := http.NewServeMux()
	api := func(p string, h http.HandlerFunc) { mux.HandleFunc("/api/"+p, h) }
	api("account", handler.Account)
	api("login", handler.Login)
	api("state", handler.State)
	api("manage", handler.Manage)
	api("shifts", handler.Shifts)
	api("money", handler.Money)
	api("notify", handler.Notify)
	api("report", handler.Report)
	api("ops", handler.Ops)
	api("approve", handler.Approve)
	api("history", handler.History)
	api("purchase", handler.Purchase)
	api("reverse", handler.Reverse)
	api("oil", handler.Oil)
	api("rate", handler.Rate)
	api("late", handler.Late)
	api("receivable", handler.Receivable)
	api("handover", handler.Handover)
	api("advance", handler.Advance)
	mux.HandleFunc("/img/", func(w http.ResponseWriter, r *http.Request) {
		r.URL.RawQuery = "file=" + strings.TrimPrefix(r.URL.Path, "/img/")
		handler.Icon(w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean(strings.TrimPrefix(r.URL.Path, "/")))
		if r.URL.Path == "/" {
			p = filepath.Join(dir, "index.html")
		}
		http.ServeFile(w, r, p)
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:4173", mux))
}
