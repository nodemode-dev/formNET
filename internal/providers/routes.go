package providers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/nodemode-dev/formnet/internal/formsecrets"
	"github.com/nodemode-dev/formnet/internal/settings"
)

// Register adds the routes in the package comment. The server's guard has
// already asked for the window key on every one of them.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/providers", s.handleGet)
	mux.HandleFunc("PUT /api/providers", s.handlePut)
	mux.HandleFunc("PUT /api/providers/{id}/key", s.handleKey)
	mux.HandleFunc("GET /api/providers/{id}/models", s.handleModels)
	mux.HandleFunc("POST /api/assistant", s.handleTurn)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func refuse(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	var keyErr *formsecrets.Error
	var provErr *ProviderError
	switch {
	case errors.As(err, &keyErr):
		status = http.StatusInternalServerError
	case errors.As(err, &provErr):
		status = http.StatusBadGateway
	}
	reply(w, status, map[string]string{"error": err.Error()})
}

func (s *Service) where() map[string]string {
	if s.keys == nil {
		return map[string]string{"store": "none", "backend": ""}
	}
	return s.keys.Where()
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	p, a := s.Setting()
	has, err := s.HasKey(p)
	out := map[string]any{"providers": p, "assistant": a, "presets": Presets, "keys": s.where(), "has_key": has, "error": ""}
	if err != nil {
		out["error"] = err.Error()
	}
	reply(w, http.StatusOK, out)
}

func (s *Service) handlePut(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Providers settings.Providers `json:"providers"`
		Assistant settings.Assistant `json:"assistant"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&in); err != nil {
		refuse(w, errors.New(`body must be JSON: {"providers": {"active", "list"}, "assistant": {"enabled"}}`))
		return
	}
	if err := s.Save(in.Providers, in.Assistant); err != nil {
		refuse(w, err)
		return
	}
	s.handleGet(w, r)
}

func (s *Service) handleKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in); err != nil {
		refuse(w, errors.New(`body must be JSON: {"key"}`))
		return
	}
	if err := s.SetKey(r.PathValue("id"), in.Key); err != nil {
		refuse(w, err)
		return
	}
	s.handleGet(w, r)
}

func (s *Service) handleModels(w http.ResponseWriter, r *http.Request) {
	models, err := s.Models(r.Context(), r.PathValue("id"))
	if err != nil {
		refuse(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"models": models})
}

func (s *Service) handleTurn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Messages []Message `json:"messages"`
		Tools    []Tool    `json:"tools"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&in); err != nil {
		refuse(w, errors.New(`body must be JSON: {"messages", "tools"}`))
		return
	}
	out, err := s.Turn(r.Context(), in.Messages, in.Tools)
	if err != nil {
		refuse(w, err)
		return
	}
	reply(w, http.StatusOK, out)
}
