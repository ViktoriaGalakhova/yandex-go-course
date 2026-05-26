//go:build !solution

package httpgauge

import (
	"fmt"
	"net/http"
	"sort"
	"sync"

	"github.com/go-chi/chi/v5"
)

type Gauge struct {
	mu     sync.Mutex
	counts map[string]int
}

func New() *Gauge {
	return &Gauge{
		counts: make(map[string]int),
	}
}

func (g *Gauge) Snapshot() map[string]int {
	g.mu.Lock()
	defer g.mu.Unlock()

	res := make(map[string]int, len(g.counts))
	for k, v := range g.counts {
		res[k] = v
	}
	return res
}

func (g *Gauge) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	snapshot := g.Snapshot()
	keys := make([]string, 0, len(snapshot))
	for k := range snapshot {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, err := fmt.Fprintf(w, "%s %d\n", k, snapshot[k]); err != nil {
			return
		}
	}
}

func (g *Gauge) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			pattern := ""
			ctx := chi.RouteContext(r.Context())
			switch {
			case ctx != nil:
				pattern = ctx.RoutePattern()
			case pattern == "":
				pattern = r.URL.Path
			}
			g.mu.Lock()
			g.counts[pattern]++
			g.mu.Unlock()
		}()

		next.ServeHTTP(w, r)
	})
}
