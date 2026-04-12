package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/ccdwi/pheno-ai/internal/domain"
	"github.com/google/uuid"
)

type SessionHandler struct {
	sessions domain.SessionRepository
	outcomes domain.OutcomeRepository
	logger   *slog.Logger
}

func NewSessionHandler(sessions domain.SessionRepository, outcomes domain.OutcomeRepository, logger *slog.Logger) *SessionHandler {
	return &SessionHandler{sessions: sessions, outcomes: outcomes, logger: logger}
}

// POST /sessions
func (h *SessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID    uuid.UUID `json:"userId"`
		SessionAt time.Time `json:"sessionAt"`
		Notes     *string   `json:"notes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	session := &domain.Session{
		ID:        uuid.New(),
		UserID:    body.UserID,
		SessionAt: body.SessionAt,
		Notes:     body.Notes,
		CreatedAt: time.Now().UTC(),
	}

	if err := h.sessions.Create(r.Context(), session); err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusCreated, session)
}

// GET /sessions/{id}
func (h *SessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	session, err := h.sessions.GetByID(r.Context(), id)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	strains, err := h.sessions.ListStrains(r.Context(), id)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	outcome, err := h.outcomes.GetBySessionID(r.Context(), id)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"session": session,
		"strains": strains,
		"outcome": outcome,
	})
}

// GET /users/{userId}/sessions
func (h *SessionHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	limit := 20
	offset := 0

	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	sessions, err := h.sessions.ListByUser(r.Context(), userID, limit, offset)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, sessions)
}

// POST /sessions/{id}/strains
func (h *SessionHandler) AddStrain(w http.ResponseWriter, r *http.Request) {
	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	var body struct {
		StrainID    *uuid.UUID               `json:"strainId"`
		ProductID   *uuid.UUID               `json:"productId"`
		ProductName *string                  `json:"productName"`
		Method      domain.ConsumptionMethod `json:"method"`
		Dose        *string                  `json:"dose"`

		CannabinoidPercents *domain.CannabinoidProfile    `json:"cannabinoidPercents"`
		CannabinoidMg       *domain.CannabinoidProfileMg  `json:"cannabinoidMg"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if body.StrainID == nil && body.ProductID == nil && body.ProductName == nil {
		writeError(w, http.StatusBadRequest, "one of strainId, productId, or productName is required")
		return
	}

	entry := domain.SessionStrain{
		ID:                  uuid.New(),
		SessionID:           sessionID,
		StrainID:            body.StrainID,
		ProductID:           body.ProductID,
		ProductName:         body.ProductName,
		Method:              body.Method,
		Dose:                body.Dose,
		CannabinoidPercents: body.CannabinoidPercents,
		CannabinoidMg:       body.CannabinoidMg,
	}

	if err := h.sessions.AddStrain(r.Context(), entry); err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusCreated, entry)
}

// PUT /sessions/{id}/outcome
func (h *SessionHandler) SaveOutcome(w http.ResponseWriter, r *http.Request) {
	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	var outcome domain.Outcome
	if err := json.NewDecoder(r.Body).Decode(&outcome); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	outcome.SessionID = sessionID

	if err := h.outcomes.Save(r.Context(), &outcome); err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, outcome)
}
