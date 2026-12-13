package admin

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/api-rate-limiting-gateway/internal/store"
)

type CreateClientRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	PlanID int    `json:"plan_id"`
}

type CreateClientResponse struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	PlanID int    `json:"plan_id"`
	APIKey string `json:"api_key"`
}

func CreateClientHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var req CreateClientRequest

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON request")
			return
		}

		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeError(w, http.StatusBadRequest, "Request must contain only one JSON object")
			return
		}

		req.Name = strings.TrimSpace(req.Name)
		req.Email = strings.TrimSpace(req.Email)

		if req.Name == "" || req.Email == "" || req.PlanID <= 0 {
			writeError(w, http.StatusBadRequest, "Name, email and valid plan_id are required")
			return
		}

		client, apiKey, err := store.CreateClient(
			r.Context(),
			db,
			req.Name,
			req.Email,
			req.PlanID,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to create client")
			return
		}

		response := CreateClientResponse{
			ID:     client.ID,
			Name:   client.Name,
			Email:  client.Email,
			PlanID: client.PlanID,
			APIKey: apiKey,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(response)
	}
}

// ListClientsHandler returns all registered API clients.
func ListClientsHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		clients, err := store.ListClients(r.Context(), db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to retrieve clients")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(clients)
	}
}

// GetClientHandler retrieves a single client using its ID.
func GetClientHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		idValue := r.PathValue("id")

		clientID, err := strconv.Atoi(idValue)
		if err != nil || clientID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid client ID")
			return
		}

		client, err := store.GetClientByID(r.Context(), db, clientID)
		if err != nil {
			if err.Error() == "client not found" {
				writeError(w, http.StatusNotFound, "Client not found")
				return
			}

			writeError(w, http.StatusInternalServerError, "Failed to retrieve client")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(client)
	}
}

// UpdateClientHandler updates an existing client's details.
func UpdateClientHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		clientID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || clientID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid client ID")
			return
		}

		var req CreateClientRequest

		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		req.Name = strings.TrimSpace(req.Name)
		req.Email = strings.TrimSpace(req.Email)

		if req.Name == "" || req.Email == "" || req.PlanID <= 0 {
			writeError(w, http.StatusBadRequest, "Name, email and valid plan_id are required")
			return
		}

		client, err := store.UpdateClient(
			r.Context(),
			db,
			clientID,
			req.Name,
			req.Email,
			req.PlanID,
		)

		if err != nil {
			if err.Error() == "client not found" {
				writeError(w, http.StatusNotFound, "Client not found")
				return
			}

			writeError(w, http.StatusInternalServerError, "Failed to update client")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(client)
	}
}

// DeleteClientHandler deactivates an existing client.
func DeleteClientHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		clientID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || clientID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid client ID")
			return
		}

		err = store.DeleteClient(r.Context(), db, clientID)

		if err != nil {
			if err.Error() == "client not found" {
				writeError(w, http.StatusNotFound, "Client not found")
				return
			}

			writeError(w, http.StatusInternalServerError, "Failed to deactivate client")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Client deactivated successfully",
		})
	}
}

// RotateAPIKeyHandler generates a new API key for a client.
func RotateAPIKeyHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		clientID, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || clientID <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid client ID")
			return
		}

		apiKey, err := store.RotateAPIKey(
			r.Context(),
			db,
			clientID,
		)

		if err != nil {
			if err.Error() == "client not found" {
				writeError(w, http.StatusNotFound, "Client not found")
				return

			}

			writeError(w, http.StatusInternalServerError, "Failed to rotate API key")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "API key rotated successfully",
			"api_key": apiKey,
		})
	}
}
