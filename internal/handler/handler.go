package handler

import (
	"encoding/json"
	"errors"
	"github.com/Tigr195/Aibolit/internal/domain"
	"go.uber.org/zap"
	"net/http"
	"strconv"

	"github.com/Tigr195/Aibolit/internal/service"
)

type Handler struct {
	svc *service.Service
	log *zap.Logger
}

func New(svc *service.Service, log *zap.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /schedule", h.createSchedule)
	mux.HandleFunc("GET /schedules", h.listSchedules)
	mux.HandleFunc("GET /schedule", h.getSchedule)
	mux.HandleFunc("GET /next_takings", h.nextTakings)
	return Logging(h.log)(mux)
}

type createRequest struct {
	UserID         string `json:"user_id"`
	Medicine       string `json:"medicine"`
	FrequencyHours int    `json:"frequency_hours"`
	DurationDays   int    `json:"duration_days"`
}

func (h *Handler) createSchedule(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	id, err := h.svc.Create(r.Context(), req.UserID, req.Medicine, req.FrequencyHours, req.DurationDays)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"schedule_id": id})
}

func (h *Handler) listSchedules(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	ids, err := h.svc.ListIDs(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]int64{"schedule_ids": ids})
}

func (h *Handler) getSchedule(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	id, err := strconv.ParseInt(r.URL.Query().Get("schedule_id"), 10, 64)
	if userID == "" || err != nil {
		writeError(w, http.StatusBadRequest, "user_id and schedule_id are required")
		return
	}
	sch, times, err := h.svc.Get(r.Context(), userID, id)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"schedule_id":     sch.ID,
		"medicine":        sch.Medicine,
		"frequency_hours": sch.FrequencyHours,
		"duration_days":   sch.DurationDays,
		"takings":         times,
	})
}

func (h *Handler) nextTakings(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	takings, err := h.svc.NextTakings(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, takings)
}

func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid input")
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "schedule not found")
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
