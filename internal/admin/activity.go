package admin

import (
	"encoding/json"
	"net/http"

	"github.com/yourusername/api-rate-limiting-gateway/internal/activity"
)

func ActivityHandler(store *activity.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(store.List()); err != nil {
			http.Error(w, "Failed to encode activity", http.StatusInternalServerError)
			return
		}
	})
}
