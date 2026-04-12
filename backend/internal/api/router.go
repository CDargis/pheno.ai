package api

import (
	"log/slog"
	"net/http"

	"github.com/ccdwi/pheno-ai/internal/domain"
)

func NewRouter(
	sessions domain.SessionRepository,
	outcomes domain.OutcomeRepository,
	strains domain.StrainRepository,
	logger *slog.Logger,
) http.Handler {
	mux := http.NewServeMux()

	sessionHandler := NewSessionHandler(sessions, outcomes, logger)
	strainHandler := NewStrainHandler(strains, logger)

	// Health
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Sessions
	mux.HandleFunc("POST /sessions", sessionHandler.Create)
	mux.HandleFunc("GET /sessions/{id}", sessionHandler.Get)
	mux.HandleFunc("POST /sessions/{id}/strains", sessionHandler.AddStrain)
	mux.HandleFunc("PUT /sessions/{id}/outcome", sessionHandler.SaveOutcome)

	// Users
	mux.HandleFunc("GET /users/{userId}/sessions", sessionHandler.ListByUser)

	// Strains
	mux.HandleFunc("POST /strains", strainHandler.Create)
	mux.HandleFunc("GET /strains", strainHandler.FindByName)
	mux.HandleFunc("GET /strains/{id}", strainHandler.Get)
	mux.HandleFunc("GET /strains/{id}/ancestors", strainHandler.ListAncestors)

	return mux
}
