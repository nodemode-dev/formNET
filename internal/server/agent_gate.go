package server

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/nodemode-dev/formnet/internal/approval"
	"github.com/nodemode-dev/formnet/internal/flow"
)

// Outside agents. `formnet mcp` reads its own key from <data>/agent-token,
// never the session token. That key reaches only the routes its tools use;
// every change it asks for is held here, on the server, until the person
// answers in the window (internal/approval). The agent cannot answer, list
// or skip the question: those need the window key (window_key.go).

// AgentTokenFile is the file in the data folder that holds the agents' key.
const AgentTokenFile = "agent-token"

// agentClient is how the window's question names who asks. It is set here,
// never taken from the caller: a name an agent sends is only a claim.
const agentClient = "An outside agent (formnet mcp)"

const agentRefused = "an outside agent's key reaches only the routes formnet mcp uses; this one is the FormNET window's"

var flowIDPath = regexp.MustCompile(`^/api/flows/[0-9a-f]{1,64}$`)

func (s *handler) agentKeyMatches(candidate string) bool {
	return s.AgentKey != "" && candidate != "" && subtle.ConstantTimeCompare([]byte(candidate), []byte(s.AgentKey)) == 1
}

// isAgent reports whether r carries the agents' key as its bearer.
func (s *handler) isAgent(r *http.Request) bool {
	bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return ok && s.agentKeyMatches(strings.TrimSpace(bearer))
}

// agentRead names the reads an agent's key may make without asking. The
// HAR export is not one of them: it is asked first (serveAgent).
func agentRead(path string) bool {
	switch path {
	case "/api/flows", "/api/hosts", "/api/machine", "/api/proxy", "/api/ca":
		return true
	}
	return flowIDPath.MatchString(path)
}

// serveAgent answers a request made with the agents' key: a read on the
// list goes through, a change goes through only once the window approves.
func (s *handler) serveAgent(w http.ResponseWriter, r *http.Request, next http.Handler) {
	path := r.URL.Path
	if r.URL.RawPath != "" {
		// An escaped path is routed differently from the one asked about; agents send plain paths.
		writeError(w, http.StatusForbidden, agentRefused)
		return
	}
	if path == "/api/flows" || path == "/api/export/har" {
		for k := range r.URL.Query() {
			if !slices.Contains(agentFlowParams, k) {
				// Body search and the other filters would let a search find what the agent may not read.
				writeError(w, http.StatusBadRequest, "an outside agent filters flows by "+strings.Join(agentFlowParams, ", ")+"; "+k+" is not one of them")
				return
			}
		}
	}
	switch {
	case r.Method == http.MethodGet && path == "/api/export/har":
		if r.URL.Query().Get("secrets") != "" {
			writeError(w, http.StatusForbidden, "an outside agent's export is always redacted; secrets is refused")
			return
		}
		q := r.URL.Query()
		filters := map[string]string{}
		for k := range q {
			filters[k] = q.Get(k)
		}
		name := r.Header.Get("X-Formnet-File-Name")
		if len(name) > 100 {
			name = name[:100]
		}
		if !s.agentAsks(w, r, approval.Request{Action: approval.ExportHAR, FileName: name, Filters: filters}) {
			return
		}
	case (r.Method == http.MethodGet || r.Method == http.MethodHead) && agentRead(path):
	case r.Method == http.MethodPost && path == "/api/flows/clear":
		if !s.agentAsks(w, r, approval.Request{Action: approval.ClearFlows, Flows: s.Store.Len()}) {
			return
		}
	case r.Method == http.MethodPost && path == "/api/proxy":
		req, ok := proxyQuestion(w, r)
		if !ok || !s.agentAsks(w, r, req) {
			return
		}
	default:
		writeError(w, http.StatusForbidden, agentRefused)
		return
	}
	next.ServeHTTP(w, r)
}

// agentFlowParams are the filters an agent may use on the flow list and the
// export: the ones formnet mcp sends. None of them reads a header or a body.
var agentFlowParams = []string{"host", "domain", "kind", "client", "q", "since", "pending", "limit"}

// agentSecretHeaders are the headers whose values an agent never reads.
var agentSecretHeaders = []string{"authorization", "proxy-authorization", "cookie", "set-cookie"}

// agentView is f as an agent may read it: the credential headers' values
// read [redacted]. f itself is not changed. Every route an agent's key
// reaches that answers with flows goes through it (agentFlows).
func agentView(f flow.Flow) flow.Flow {
	out := f
	out.Request.Headers = redactedHeaders(f.Request.Headers)
	if f.Response != nil {
		resp := *f.Response
		resp.Headers = redactedHeaders(f.Response.Headers)
		out.Response = &resp
	}
	return out
}

// agentFlows applies agentView to every flow when r carries the agents' key.
func (s *handler) agentFlows(r *http.Request, flows []flow.Flow) []flow.Flow {
	if !s.isAgent(r) {
		return flows
	}
	out := make([]flow.Flow, len(flows))
	for i, f := range flows {
		out[i] = agentView(f)
	}
	return out
}

func redactedHeaders(h []flow.Header) []flow.Header {
	out := make([]flow.Header, len(h))
	for i, x := range h {
		out[i] = x
		if slices.Contains(agentSecretHeaders, strings.ToLower(x.Name)) {
			out[i].Value = "[redacted]"
		}
	}
	return out
}

// proxyQuestion reads an agent's POST /api/proxy, which may change one
// thing per call, and puts the body back for the handler.
func proxyQuestion(w http.ResponseWriter, r *http.Request) (approval.Request, bool) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10+1))
	if err != nil || len(raw) > 64<<10 {
		writeError(w, http.StatusBadRequest, "the body is larger than 64 KiB")
		return approval.Request{}, false
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	var in struct {
		Intercept   json.RawMessage `json:"intercept"`
		Passthrough *[]string       `json:"passthrough"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || (in.Intercept == nil) == (in.Passthrough == nil) {
		writeError(w, http.StatusBadRequest, `an outside agent changes one thing per call: {"intercept": "auto"|"on"|"off"} or {"passthrough": [patterns]}`)
		return approval.Request{}, false
	}
	if in.Passthrough != nil {
		return approval.Request{Action: approval.SetPassthrough, Patterns: *in.Passthrough}, true
	}
	var mode string
	if json.Unmarshal(in.Intercept, &mode) != nil {
		writeError(w, http.StatusBadRequest, "intercept must be auto, on or off")
		return approval.Request{}, false
	}
	return approval.Request{Action: approval.SetInterception, Mode: mode}, true
}

// agentAsks puts req to the window and waits. It writes the refusal and
// returns false unless the person approved.
func (s *handler) agentAsks(w http.ResponseWriter, r *http.Request, req approval.Request) bool {
	req.Client = agentClient
	outcome, err := s.Approvals.Ask(r.Context(), req)
	switch {
	case errors.Is(err, approval.ErrNoWindow):
		writeError(w, http.StatusConflict, err.Error())
		return false
	case errors.Is(err, approval.ErrBusy), errors.Is(err, approval.ErrWaiting):
		writeError(w, http.StatusTooManyRequests, err.Error())
		return false
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
		return false
	}
	switch outcome {
	case approval.Approved:
		return true
	case approval.Declined:
		writeError(w, http.StatusForbidden, fmt.Sprintf("The person declined %s in the FormNET window; nothing was changed. Do not retry unless they ask you to.", req.Action))
	case approval.Timeout:
		writeError(w, http.StatusForbidden, fmt.Sprintf("Nobody answered in the FormNET window within %d seconds, so %s was not run and nothing was changed. Ask the person, then call again.", int(s.Approvals.WaitFor().Seconds()), req.Action))
	default:
		writeError(w, http.StatusForbidden, fmt.Sprintf("%s was withdrawn before the window answered; nothing was changed.", req.Action))
	}
	return false
}
