package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"points-api/model"
	"points-api/store"
)

type Handler struct {
	store *store.Store
}

func New(s *store.Store) *Handler {
	return &Handler{store: s}
}

func (h *Handler) AddPoints(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	var req struct {
		Amount    int        `json:"amount"`
		Reason    string     `json:"reason"`
		ExpiresAt *time.Time `json:"expiresAt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Amount < 1 {
		writeError(w, http.StatusBadRequest, "amount must be at least 1")
		return
	}
	if req.ExpiresAt != nil && !req.ExpiresAt.After(time.Now()) {
		writeError(w, http.StatusBadRequest, "expiresAt must be in the future")
		return
	}

	history, _ := h.store.AddPoints(userID, req.Amount, req.Reason, req.ExpiresAt)
	writeJSON(w, http.StatusOK, history)
}

func (h *Handler) UsePoints(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	var req struct {
		Amount int    `json:"amount"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Amount < 1 {
		writeError(w, http.StatusBadRequest, "amount must be at least 1")
		return
	}

	history, err := h.store.UsePoints(userID, req.Amount, req.Reason)
	if err != nil {
		if errors.Is(err, store.ErrInsufficientBalance) {
			writeError(w, http.StatusUnprocessableEntity, "insufficient balance")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, history)
}

func (h *Handler) CancelPoints(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	var req struct {
		HistoryID string `json:"historyId"`
		Reason    string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.HistoryID == "" {
		writeError(w, http.StatusBadRequest, "historyId is required")
		return
	}
	if req.Reason == "" {
		writeError(w, http.StatusBadRequest, "reason is required")
		return
	}

	history, err := h.store.CancelPoints(userID, req.HistoryID, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrHistoryNotFound):
			writeError(w, http.StatusBadRequest, "history not found")
		case errors.Is(err, store.ErrCancelAddNotAllowed):
			writeError(w, http.StatusBadRequest, "cannot cancel an add transaction")
		case errors.Is(err, store.ErrAlreadyCanceled):
			writeError(w, 208, "already canceled")
		case errors.Is(err, store.ErrPointsExpired):
			writeError(w, http.StatusUnprocessableEntity, "points expired")
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, history)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	balance := h.store.GetBalance(userID)
	writeJSON(w, http.StatusOK, map[string]any{
		"userId":  userID,
		"balance": balance,
	})
}

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	history := h.store.GetHistory(userID)

	now := time.Now()
	resp := make([]historyResponse, 0, len(history))
	for _, item := range history {
		resp = append(resp, historyResponse{
			PointHistory: item,
			Expired:      item.ExpiresAt != nil && !item.ExpiresAt.After(now),
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

// historyResponse augments a stored record with the expired flag, computed
// against the current time when the response is generated.
type historyResponse struct {
	model.PointHistory
	Expired bool `json:"expired"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
