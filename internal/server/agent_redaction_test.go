package server

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/nodemode-dev/formnet/internal/flow"
)

const agentSecret = "s3cret-0b5e55ed"

func addSecretFlow(store *flow.Store) {
	store.Add(flow.Flow{ID: "cd", Kind: flow.KindHTTP, Method: "POST",
		Request: flow.Message{Headers: []flow.Header{{Name: "Authorization", Value: "Bearer " + agentSecret}, {Name: "Cookie", Value: "sid=" + agentSecret}},
			Body: []byte(`{"password":"` + agentSecret + `"}`), ContentType: "application/json"},
		Response: &flow.Message{Headers: []flow.Header{{Name: "Set-Cookie", Value: "sid=" + agentSecret}}},
	}.WithURL("http://a.example/login"))
}

func agentBody(t *testing.T, res *http.Response) string {
	t.Helper()
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return string(raw)
}

func TestAgentListNeverCarriesCredentialValues(t *testing.T) {
	srv, store, _ := newTest(t)
	addSecretFlow(store)
	res := asAgent(t, srv, "GET", "/api/flows", "")
	if got := agentBody(t, res); res.StatusCode != 200 || strings.Contains(got, agentSecret) || !strings.Contains(got, `"id":"cd"`) {
		t.Fatalf("agent list: %d %s", res.StatusCode, got)
	}
	if got := agentBody(t, do(t, srv, "GET", "/api/flows", "", nil)); !strings.Contains(got, agentSecret) {
		t.Fatal("the window's list is as captured")
	}
}

func TestAgentSearchCannotFindSecretValues(t *testing.T) {
	srv, store, _ := newTest(t)
	addSecretFlow(store)
	for _, query := range []string{"q=" + agentSecret, "body=" + agentSecret, "body=!" + agentSecret} {
		res := asAgent(t, srv, "GET", "/api/flows?"+query, "")
		got := agentBody(t, res)
		if res.StatusCode == 200 && strings.Contains(got, `"id":"cd"`) {
			t.Errorf("agent search %s found the flow: %s", query, got)
		}
		if strings.Contains(got, agentSecret) {
			t.Errorf("agent search %s leaked the value", query)
		}
	}
	if res := asAgent(t, srv, "GET", "/api/export/har?body="+agentSecret, ""); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("agent export with a body filter: %d", res.StatusCode)
	}
}

func TestAgentReadsCarryNoSecretsOrKeys(t *testing.T) {
	srv, store, _ := newTest(t)
	addSecretFlow(store)
	for _, path := range []string{"/api/hosts", "/api/machine", "/api/proxy", "/api/ca"} {
		res := asAgent(t, srv, "GET", path, "")
		got := agentBody(t, res)
		if res.StatusCode != 200 || strings.Contains(got, agentSecret) || strings.Contains(got, "PRIVATE KEY") {
			t.Errorf("%s: %d %s", path, res.StatusCode, got)
		}
	}
	if res := asAgent(t, srv, "GET", "/ca.pem", ""); res.StatusCode != http.StatusForbidden {
		t.Errorf("/ca.pem with the agents' key: %d", res.StatusCode)
	}
}
