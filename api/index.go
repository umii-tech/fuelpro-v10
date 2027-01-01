package handler

import (
	"net/http"
	"strings"

	"fuelpro/pkg/handlers"
)

// Handler routes every /api/<name> request to its handler, so the whole
// API is one serverless function instead of thirteen.
func Handler(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/")
	if i := strings.IndexByte(name, '/'); i >= 0 {
		name = name[:i]
	}
	switch name {
	case "account":
		handlers.Account(w, r)
	case "approve":
		handlers.Approve(w, r)
	case "history":
		handlers.History(w, r)
	case "login":
		handlers.Login(w, r)
	case "manage":
		handlers.Manage(w, r)
	case "money":
		handlers.Money(w, r)
	case "ops":
		handlers.Ops(w, r)
	case "purchase":
		handlers.Purchase(w, r)
	case "report":
		handlers.Report(w, r)
	case "restore":
		handlers.Restore(w, r)
	case "reverse":
		handlers.Reverse(w, r)
	case "shifts":
		handlers.Shifts(w, r)
	case "state":
		handlers.State(w, r)
	default:
		http.NotFound(w, r)
	}
}
