package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/nodemode-dev/formnet/internal/approval"
)

// registerApprovals adds the routes of the window's question before an
// agent changes the recording or the proxy (internal/approval).
func (s *handler) registerApprovals(mux *http.ServeMux) {
	desk := s.Approvals
	mux.HandleFunc("GET /api/approvals", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"pending": desk.List(), "wait_seconds": int(desk.WaitFor().Seconds())})
	})
	mux.HandleFunc("POST /api/approvals", func(w http.ResponseWriter, r *http.Request) {
		var in approval.Request
		if !decodeStrict(w, r, 64<<10, &in, `body must be JSON: {"action": ..., and the action's details}`) {
			return
		}
		outcome, err := desk.Ask(r.Context(), in)
		switch {
		case errors.Is(err, approval.ErrNoWindow):
			writeError(w, http.StatusConflict, err.Error())
		case errors.Is(err, approval.ErrBusy):
			writeError(w, http.StatusTooManyRequests, err.Error())
		case err != nil:
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeJSON(w, http.StatusOK, map[string]any{"outcome": outcome, "approved": outcome == approval.Approved})
		}
	})
	mux.HandleFunc("POST /api/approvals/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Approve *bool `json:"approve"`
		}
		if !decodeStrict(w, r, 4<<10, &in, `body must be JSON: {"approve": true} or {"approve": false}`) {
			return
		}
		if in.Approve == nil {
			writeError(w, http.StatusBadRequest, `approve: is required, true or false`)
			return
		}
		outcome, err := desk.Decide(r.PathValue("id"), *in.Approve)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"outcome": outcome})
	})
}

// approvalEvents subscribes a window's stream to the questions.
func (s *handler) approvalEvents(ctx context.Context) <-chan approval.Event {
	return s.Approvals.Subscribe(ctx)
}
