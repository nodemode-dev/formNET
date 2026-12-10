package server

import (
	"net/http"
	"testing"

	"github.com/nodemode-dev/formnet/internal/flow"
)

// WindowHeaderForTest is the window key's header, spelled out so these
// tests read the same against any version of the server.
const WindowHeaderForTest = "X-Formnet-Window"

// These hold with the session token alone, which any program of the
// person's can read from <data>/token: it must not be enough to answer the
// window's question or to change anything.

func TestSessionTokenAloneCannotAnswerTheWindowsQuestion(t *testing.T) {
	srv, _, _ := newTest(t)
	res := do(t, srv, http.MethodPost, "/api/approvals/0123456789abcdef01234567", `{"approve":true}`,
		map[string]string{"Origin": "", "Sec-Fetch-Site": "", WindowHeaderForTest: ""})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("an answer without the window key: status %d, want 403", res.StatusCode)
	}
	res = do(t, srv, http.MethodPost, "/api/approvals/0123456789abcdef01234567", `{"approve":true}`,
		map[string]string{"Origin": "http://127.0.0.1:8760", "Sec-Fetch-Site": "same-origin", WindowHeaderForTest: ""})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("an answer with browser headers but no window key: status %d, want 403", res.StatusCode)
	}
}

func TestWriteWithoutOriginIsRefused(t *testing.T) {
	srv, store, _ := newTest(t)
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	res := do(t, srv, http.MethodPost, "/api/flows/clear", "", map[string]string{"Origin": "", "Sec-Fetch-Site": ""})
	if res.StatusCode != http.StatusForbidden || store.Len() != 1 {
		t.Fatalf("a write with no Origin: status %d, flows %d; want 403 and nothing cleared", res.StatusCode, store.Len())
	}
}

func TestSessionTokenAloneCannotListTheQuestions(t *testing.T) {
	srv, _, _ := newTest(t)
	if res := do(t, srv, http.MethodGet, "/api/approvals", "", map[string]string{WindowHeaderForTest: ""}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
}

func TestSessionTokenAloneCannotOpenATerminal(t *testing.T) {
	srv, _, _ := newTest(t)
	res := do(t, srv, http.MethodPost, "/api/terminal", `{"kind":"shell"}`, map[string]string{"Origin": "", "Sec-Fetch-Site": "", WindowHeaderForTest: ""})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
}
