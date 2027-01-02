package handler

import (
	"net/http"
	"strings"

	"fuelpro/pkg/routes"
)

var handlers = map[string]http.HandlerFunc{
	"account":  routes.Account,
	"approve":  routes.Approve,
	"history":  routes.History,
	"icon":     routes.Icon,
	"login":    routes.Login,
	"manage":   routes.Manage,
	"money":    routes.Money,
	"notify":   routes.Notify,
	"oil":      routes.Oil,
	"ops":      routes.Ops,
	"purchase": routes.Purchase,
	"rate":     routes.Rate,
	"report":   routes.Report,
	"reverse":  routes.Reverse,
	"handover": routes.Handover,
	"advance": routes.Advance,
	"late": routes.Late,
	"receivable": routes.Receivable,
	"shifts":   routes.Shifts,
	"state":    routes.State,
}

// Handler serves every /api/<name> request; vercel.json rewrites them here.
func Handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("route")
	if name == "" {
		name = strings.TrimPrefix(r.URL.Path, "/api/")
	}
	if h, ok := handlers[name]; ok {
		h(w, r)
		return
	}
	http.NotFound(w, r)
}
