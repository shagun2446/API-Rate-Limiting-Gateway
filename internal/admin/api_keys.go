package admin

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// ListAPIKeysHandler returns all API keys with client details.
func ListAPIKeysHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		keys, err := store.ListAPIKeys(r.Context(), db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve API keys")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(keys)
	}
}

// RevokeAPIKeyHandler deactivates an individual API key.
func RevokeAPIKeyHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid API key ID")
			return
		}

		err = store.RevokeAPIKey(r.Context(), db, id)

		if err != nil {
			if err.Error() == "API key not found or already inactive" {
				writeError(w, http.StatusNotFound, "API key not found or already inactive")
				return
			}

			writeError(w, http.StatusInternalServerError, "Failed to revoke API key")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "API key revoked successfully",
		})
	}
}