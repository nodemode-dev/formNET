package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/nodemode-dev/formnet/internal/approval"
)

// registerApprovals adds the window's side of the question asked before an
// outside agent changes the recording or the proxy (internal/approval). The
// question itself is asked by the agent gate (agent_gate.go); the guard lets
// only the window list and answer.
func (s *handler) registerApprovals(mux *http.ServeMux) {
	desk := s.Approvals
	mux.HandleFunc("GET /api/approvals", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"pending": desk.List(), "wait_seconds": int(desk.WaitFor().Seconds())})
	})
	mux.HandleFunc("POST /api/approvals/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Answer  string `json:"answer"`
			Approve *bool  `json:"approve"` // the older form: true is once, false is deny
		}
		if !decodeStrict(w, r, 4<<10, &in, `body must be JSON: {"answer": "deny"|"once"|"always"}`) {
			return
		}
		answer := in.Answer
		if answer == "" && in.Approve != nil {
			answer = approval.AnswerDeny
			if *in.Approve {
				answer = approval.AnswerOnce
			}
		}
		outcome, err := desk.Decide(r.PathValue("id"), answer)
		if errors.Is(err, approval.ErrAnswer) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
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
