package server

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
)

// The window's own key. The run's session token is written to <data>/token
// so `formnet open`, `formnet url` and scripts can find this run; any
// program of the person's can read that file, so the token alone cannot tell
// the window from another program. The window key can: it is never written
// to disk and only its hash is kept here. The desktop app reads it from the
// server's stdout (Deps.WindowKey). A page opened in a browser claims it once
// per run with POST /api/window/key and the run's claim code, which `formnet
// serve` prints in the address it logs (/?token=...#claim=..., the fragment
// never reaches a server) and never writes to disk (Deps.ClaimCode). Without
// the code a page reads but cannot change anything; a second claim is
// refused and shown.
//
// Answering an agent's question, every write and the window-only reads
// (the waiting questions, the terminal dock) need it.

// WindowHeader carries the window key on fetches; the stream and the
// terminal socket, which cannot set headers, send it as ?window=.
const WindowHeader = "X-Formnet-Window"

// windowOnly is the refusal for a request that needs the window key.
const windowOnly = "only the FormNET window can do this: answer an agent's question, change a setting or open a terminal"

type windowKey struct {
	mu          sync.Mutex
	digest      [32]byte
	set         bool
	delivered   bool // given by the launcher; the claim route stays closed
	code        [32]byte
	hasCode     bool
	secondClaim bool
}

func newWindowKey(given, claimCode string) *windowKey {
	k := &windowKey{}
	if given != "" {
		k.digest, k.set, k.delivered = sha256.Sum256([]byte(given)), true, true
	}
	if claimCode != "" {
		k.code, k.hasCode = sha256.Sum256([]byte(claimCode)), true
	}
	return k
}

// errNoClaim and errClaimed are the two refusals of a claim.
var (
	errNoClaim = "this page was not opened from the address formnet serve printed, so it can read but cannot answer agents, change settings or open terminals"
	errClaimed = "another FormNET window already holds this run's window key, so this page can read but not answer agents or change settings; use that window, or restart FormNET"
)

// claim hands a new key to the first page that brings the run's claim code.
func (k *windowKey) claim(code string) (string, string) {
	sum := sha256.Sum256([]byte(code))
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.hasCode || code == "" || subtle.ConstantTimeCompare(sum[:], k.code[:]) != 1 {
		return "", errNoClaim
	}
	if k.set {
		k.secondClaim = true
		return "", errClaimed
	}
	key := NewKey()
	k.digest, k.set = sha256.Sum256([]byte(key)), true
	return key, ""
}

func (k *windowKey) valid(given string) bool {
	if given == "" {
		return false
	}
	sum := sha256.Sum256([]byte(given))
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.set && subtle.ConstantTimeCompare(sum[:], k.digest[:]) == 1
}

func (k *windowKey) state() map[string]bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return map[string]bool{"claimed": k.set, "second_claim": k.secondClaim, "desktop": k.delivered}
}

// NewKey returns a fresh random key for a window or for outside agents.
func NewKey() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("server: no randomness for a key: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// windowHeld reports whether r carries this run's window key.
func (s *handler) windowHeld(r *http.Request) bool {
	given := r.Header.Get(WindowHeader)
	if given == "" {
		given = r.URL.Query().Get("window")
	}
	return s.window.valid(given)
}

// windowOnlyRead names the reads only the window may make: the questions
// waiting for it, and the terminal dock.
func windowOnlyRead(path string) bool {
	return path == "/api/approvals" || path == "/api/terminal" || strings.HasPrefix(path, "/api/terminal/") ||
		path == "/api/providers" || strings.HasPrefix(path, "/api/providers/") || path == "/api/assistant"
}

func (s *handler) registerWindowKey(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/window/key", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.window.state())
	})
	mux.HandleFunc("POST /api/window/key", func(w http.ResponseWriter, r *http.Request) {
		if s.window.delivered {
			writeError(w, http.StatusNotFound, "no such route")
			return
		}
		var in struct {
			Claim string `json:"claim"`
		}
		if !decodeStrict(w, r, 1<<10, &in, `body must be JSON: {"claim": "<the code from the address formnet serve printed>"}`) {
			return
		}
		key, refused := s.window.claim(in.Claim)
		switch refused {
		case errNoClaim:
			writeError(w, http.StatusForbidden, refused)
			return
		case errClaimed:
			writeError(w, http.StatusConflict, refused)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"key": key, "header": WindowHeader})
	})
}
