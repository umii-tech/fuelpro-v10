package routes

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"fuelpro/pkg/app"
)

type oilRow struct {
	Name  string  `json:"name"`
	Date  string  `json:"date"`
	Price float64 `json:"price"`
	Prev  float64 `json:"prev"`
}

var oilCache struct {
	sync.Mutex
	rows []oilRow
	at   time.Time
}

// Oil returns the latest two EIA daily spot prices for Brent and WTI. The key stays on the server.
func Oil(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := app.Guard(w, r, http.MethodGet); !ok {
		return
	}
	key := strings.TrimSpace(os.Getenv("EIA_API_KEY"))
	if key == "" {
		app.Fail(w, 503, "EIA_API_KEY is missing on this deployment: add it for this environment in Vercel and redeploy")
		return
	}
	oilCache.Lock()
	defer oilCache.Unlock()
	if time.Since(oilCache.at) > 6*time.Hour {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://api.eia.gov/v2/petroleum/pri/spt/data/?frequency=daily&data%5B0%5D=value&facets%5Bseries%5D%5B%5D=RBRTE&facets%5Bseries%5D%5B%5D=RWTC&sort%5B0%5D%5Bcolumn%5D=period&sort%5B0%5D%5Bdirection%5D=desc&length=20", nil)
		if err != nil {
			app.Fail(w, 502, "oil price source is unavailable")
			return
		}
		req.Header.Set("X-Api-Key", key)
		res, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
		if err != nil {
			app.Fail(w, 502, "oil price source is unavailable")
			return
		}
		defer res.Body.Close()
		var body struct {
			Response struct {
				Data []struct {
					Period string      `json:"period"`
					Series string      `json:"series"`
					Value  json.Number `json:"value"`
				} `json:"data"`
			} `json:"response"`
		}
		if res.StatusCode != 200 {
			app.Fail(w, 502, fmt.Sprintf("EIA refused the request (HTTP %d): check the API key", res.StatusCode))
			return
		}
		if json.NewDecoder(res.Body).Decode(&body) != nil {
			app.Fail(w, 502, "oil price source is unavailable")
			return
		}
		var rows []oilRow
		for _, s := range [][2]string{{"RBRTE", "Brent"}, {"RWTC", "WTI"}} {
			row := oilRow{Name: s[1]}
			for _, d := range body.Response.Data {
				v, err := d.Value.Float64()
				if d.Series != s[0] || err != nil {
					continue
				}
				if row.Date == "" {
					row.Date, row.Price = d.Period, v
				} else {
					row.Prev = v
					rows = append(rows, row)
					break
				}
			}
		}
		if len(rows) == 0 {
			app.Fail(w, 502, "oil price source returned no data")
			return
		}
		oilCache.rows, oilCache.at = rows, time.Now()
	}
	app.JSON(w, 200, oilCache.rows)
}
