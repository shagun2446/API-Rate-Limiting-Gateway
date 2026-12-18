package admin

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/api-rate-limiting-gateway/internal/policy"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

// refreshPolicyManager reloads policies from PostgreSQL into memory.
func refreshPolicyManager(
	r *http.Request,
	db *pgxpool.Pool,
	manager *policy.Manager,
) error {
	if manager == nil {
		return nil
	}

	policies, err := store.ListRateLimitPolicies(r.Context(), db)
	if err != nil {
		return err
	}

	manager.Replace(policies)
	return nil
}

func ListRateLimitPoliciesHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		policies, err := store.ListRateLimitPolicies(r.Context(), db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve policies")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(policies)
	}
}

func CreateRateLimitPolicyHandler(
	db *pgxpool.Pool,
	managers ...*policy.Manager,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var p store.RateLimitPolicy

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON request")
			return
		}

		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeError(w, http.StatusBadRequest, "Request must contain only one JSON object")
			return
		}

		if err := store.ValidatePolicy(&p); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		created, err := store.CreateRateLimitPolicy(r.Context(), db, &p)
		if err != nil {
			writeError(w, http.StatusConflict, "Could not create policy. Check for duplicate route and identity.")
			return
		}

		if len(managers) > 0 {
			if err := refreshPolicyManager(r, db, managers[0]); err != nil {
				writeError(w, http.StatusInternalServerError, "Policy saved but runtime refresh failed")
				return
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)
	}
}

func UpdateRateLimitPolicyHandler(
	db *pgxpool.Pool,
	managers ...*policy.Manager,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid policy ID")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var p store.RateLimitPolicy

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON request")
			return
		}

		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeError(w, http.StatusBadRequest, "Request must contain only one JSON object")
			return
		}

		if err := store.ValidatePolicy(&p); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		updated, err := store.UpdateRateLimitPolicy(
			r.Context(), db, id, &p,
		)

		if err != nil {
			if err.Error() == "policy not found" {
				writeError(w, http.StatusNotFound, "Policy not found")
				return
			}

			writeError(w, http.StatusConflict, "Could not update policy. Check for duplicate route and identity.")
			return
		}

		if len(managers) > 0 {
			if err := refreshPolicyManager(r, db, managers[0]); err != nil {
				writeError(w, http.StatusInternalServerError, "Policy updated but runtime refresh failed")
				return
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updated)
	}
}

func DeleteRateLimitPolicyHandler(
	db *pgxpool.Pool,
	managers ...*policy.Manager,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid policy ID")
			return
		}

		err = store.DeleteRateLimitPolicy(r.Context(), db, id)
		if err != nil {
			if err.Error() == "policy not found" {
				writeError(w, http.StatusNotFound, "Policy not found")
				return
			}

			writeError(w, http.StatusInternalServerError, "Failed to delete policy")
			return
		}

		if len(managers) > 0 {
			if err := refreshPolicyManager(r, db, managers[0]); err != nil {
				writeError(w, http.StatusInternalServerError, "Policy deleted but runtime refresh failed")
				return
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Policy deleted successfully",
		})
	}
}
