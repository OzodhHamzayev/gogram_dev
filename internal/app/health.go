package app

import (
	"context"
	"net/http"
	"time"
)

type pinger interface {
	Ping(context.Context) error
}


func healthHandler(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		 
		w.Header().Set("Content-Type", "application/json")

		if err := db.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status": "db_unavailable"}`))
			return
		}
		_, _ = w.Write([]byte(`{"status": "ok"}`))
	}
}