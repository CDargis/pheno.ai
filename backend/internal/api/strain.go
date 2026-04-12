package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/ccdwi/pheno-ai/internal/domain"
	"github.com/google/uuid"
)

type StrainHandler struct {
	strains domain.StrainRepository
	logger  *slog.Logger
}

func NewStrainHandler(strains domain.StrainRepository, logger *slog.Logger) *StrainHandler {
	return &StrainHandler{strains: strains, logger: logger}
}

// GET /strains/{id}
func (h *StrainHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid strain id")
		return
	}

	strain, err := h.strains.GetByID(r.Context(), id)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, strain)
}

// GET /strains?name=...
func (h *StrainHandler) FindByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		writeError(w, http.StatusBadRequest, "name query parameter is required")
		return
	}

	strain, err := h.strains.FindByName(r.Context(), name)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, strain)
}

// GET /strains/{id}/ancestors
func (h *StrainHandler) ListAncestors(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid strain id")
		return
	}

	ancestors, err := h.strains.ListAncestors(r.Context(), id)
	if err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusOK, ancestors)
}

// POST /strains
func (h *StrainHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CanonicalName     string   `json:"canonicalName"`
		Aliases           []string `json:"aliases"`
		IndicaSativaRatio *float64 `json:"indicaSativaRatio"`
		FamilyTags        []string `json:"familyTags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if body.CanonicalName == "" {
		writeError(w, http.StatusBadRequest, "canonicalName is required")
		return
	}

	strain := &domain.Strain{
		ID:                uuid.New(),
		CanonicalName:     body.CanonicalName,
		Aliases:           body.Aliases,
		IndicaSativaRatio: body.IndicaSativaRatio,
		FamilyTags:        body.FamilyTags,
		EnrichmentStatus:  domain.EnrichmentPending,
		CreatedAt:         time.Now().UTC(),
	}

	if err := h.strains.Create(r.Context(), strain); err != nil {
		handleErr(w, h.logger, err)
		return
	}

	writeJSON(w, http.StatusCreated, strain)
}
