package admin

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
)

// AdminAuth protects admin endpoints using a separate admin token.
func AdminAuth(adminToken string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if adminToken == "" {
			writeError(w, http.StatusServiceUnavailable, "Admin authentication is not configured")
			return
		}

		providedToken := strings.TrimSpace(r.Header.Get("X-Admin-Token"))

		if providedToken == "" {
			authHeader := r.Header.Get("Authorization")
			token, found := strings.CutPrefix(authHeader, "Bearer ")

			if found {
				providedToken = strings.TrimSpace(token)
			}
		}

		if subtle.ConstantTimeCompare(
			[]byte(providedToken),
			[]byte(adminToken),
		) != 1 {
			writeError(w, http.StatusUnauthorized, "Invalid admin token")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}
