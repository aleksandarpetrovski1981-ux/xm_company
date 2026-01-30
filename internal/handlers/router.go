package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/aleksandarpetrovski1981-ux/xm_company/internal/middleware"
	"github.com/aleksandarpetrovski1981-ux/xm_company/pkg/auth"
	"github.com/gorilla/mux"
)

// SetupRouter configures and returns the application router
func SetupRouter(companyHandler *CompanyHandler, jwtManager *auth.JWTManager) *mux.Router {
	r := mux.NewRouter()

	// Apply global middleware
	r.Use(middleware.RecoveryMiddleware)
	r.Use(middleware.CORSMiddleware)

	// Public routes
	r.HandleFunc("/health", healthCheckHandler).Methods("GET")
	r.HandleFunc("/api/v1/auth/token", generateTokenHandler(jwtManager)).Methods("POST")

	// Protected routes (require JWT)
	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(middleware.JWTAuthMiddleware(jwtManager))

	// Company routes
	api.HandleFunc("/companies", companyHandler.CreateCompany).Methods("POST")
	api.HandleFunc("/companies/{uuid}", companyHandler.GetCompany).Methods("GET")
	api.HandleFunc("/companies/{uuid}", companyHandler.PatchCompany).Methods("PATCH")
	api.HandleFunc("/companies/{uuid}", companyHandler.DeleteCompany).Methods("DELETE")

	return r
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// generateTokenHandler generates a JWT token (for testing/demo purposes)
// In production, this should integrate with your auth system
func generateTokenHandler(jwtManager *auth.JWTManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserID string `json:"user_id"`
			Email  string `json:"email"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondWithError(w, http.StatusBadRequest, "invalid request")
			return
		}

		if req.UserID == "" || req.Email == "" {
			respondWithError(w, http.StatusBadRequest, "user_id and email are required")
			return
		}

		token, err := jwtManager.GenerateToken(req.UserID, req.Email)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "failed to generate token")
			return
		}

		respondWithJSON(w, http.StatusOK, map[string]string{"token": token})
	}
}
