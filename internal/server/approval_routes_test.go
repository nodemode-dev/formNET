package server

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nodemode-dev/formnet/internal/flow"
	"github.com/nodemode-dev/formnet/internal/machine"
)

// asAgent sends a request with the outside agents' key, as formnet mcp does:
// no Origin, no window key.
func asAgent(t *testing.T, srv *httptest.Server, method, path, body string) *http.Response {
	t.Helper()
	return do(t, srv, method, path, body, map[string]string{"Authorization": "Bearer " + testAgentKey, WindowHeader: "", "Origin": ""})
}

// windowStream opens the event stream as the window and returns a reader of
// named events.
func windowStream(t *testing.T, srv *httptest.Server, window string) func(event string) map[string]any {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/stream?token="+testToken+"&window="+window, nil)
	req.Host = "127.0.0.1:8760"
	stream, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stream.Body.Close() })
	lines := bufio.NewScanner(stream.Body)
	return func(event string) map[string]any {
		for lines.Scan() {
			if lines.Text() != "event: "+event {
				continue
			}
			lines.Scan()
			var v map[string]any
			_ = json.Unmarshal([]byte(strings.TrimPrefix(lines.Text(), "data: ")), &v)
			return v
		}
		t.Fatalf("no %s event", event)
		return nil
	}
}

func TestAgentChangeNeedsAnOpenWindow(t *testing.T) {
	srv, store, _ := newTest(t)
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	res := asAgent(t, srv, "POST", "/api/flows/clear", `{}`)
	if res.StatusCode != http.StatusConflict || store.Len() != 1 {
		t.Fatalf("status %d flows %d", res.StatusCode, store.Len())
	}
	if !strings.Contains(decode(t, res)["error"].(string), "window") {
		t.Fatal("the refusal must say a window is needed")
	}
}

func TestStreamWithoutWindowKeyIsNotAWindow(t *testing.T) {
	srv, store, _ := newTest(t)
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	windowStream(t, srv, "wrong-key")("hello")
	if res := asAgent(t, srv, "POST", "/api/flows/clear", `{}`); res.StatusCode != http.StatusConflict || store.Len() != 1 {
		t.Fatalf("a stream without the window key must not count as a window: status %d", res.StatusCode)
	}
}

func TestAgentChangeIsAskedServerSidePerCallAndPerTool(t *testing.T) {
	srv, store, px := newTest(t)
	next := windowStream(t, srv, testWindowKey)
	next("hello")
	ask := func(path, body string) chan *http.Response {
		out := make(chan *http.Response, 1)
		go func() { out <- asAgent(t, srv, "POST", path, body) }()
		return out
	}
	answer := func(id, how string) {
		if res := do(t, srv, "POST", "/api/approvals/"+id, `{"answer":"`+how+`"}`, nil); res.StatusCode != 200 {
			t.Fatalf("answer %s: %d", how, res.StatusCode)
		}
	}

	// deny: nothing changes, and the agent is told not to retry
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	got := ask("/api/flows/clear", `{}`)
	asked := next("approval.asked")
	p := asked["pending"].(map[string]any)
	if p["action"] != "clear_flows" || p["flows"].(float64) != 1 || !strings.Contains(p["client"].(string), "outside agent") || len(p["offers"].([]any)) != 3 {
		t.Fatalf("asked: %v", asked)
	}
	// the agent's key can neither list nor answer the question
	if res := asAgent(t, srv, "GET", "/api/approvals", ""); res.StatusCode != http.StatusForbidden {
		t.Fatalf("agent listed the questions: %d", res.StatusCode)
	}
	if res := asAgent(t, srv, "POST", "/api/approvals/"+asked["id"].(string), `{"answer":"always"}`); res.StatusCode != http.StatusForbidden {
		t.Fatalf("agent answered its own question: %d", res.StatusCode)
	}
	answer(asked["id"].(string), "deny")
	if res := <-got; res.StatusCode != http.StatusForbidden || !strings.Contains(decode(t, res)["error"].(string), "declined") || store.Len() != 1 {
		t.Fatalf("denied: status %d, flows %d", res.StatusCode, store.Len())
	}
	next("approval.done")

	// once: this call acts, the next one is asked again
	got = ask("/api/proxy", `{"passthrough":["*.apple.com"]}`)
	asked = next("approval.asked")
	if p := asked["pending"].(map[string]any); p["action"] != "set_passthrough" || p["patterns"].([]any)[0] != "*.apple.com" {
		t.Fatalf("asked: %v", asked)
	}
	answer(asked["id"].(string), "once")
	if res := <-got; res.StatusCode != 200 || len(px.status.Passthrough) != 1 {
		t.Fatalf("once: status %d", res.StatusCode)
	}
	next("approval.done")

	// always for this tool: asked once, then not again, and only for that tool
	got = ask("/api/flows/clear", `{}`)
	asked = next("approval.asked")
	answer(asked["id"].(string), "always")
	if res := <-got; res.StatusCode != 200 || store.Len() != 0 {
		t.Fatalf("always: status %d", res.StatusCode)
	}
	next("approval.done")
	store.Add(flow.Flow{ID: "2", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	if res := asAgent(t, srv, "POST", "/api/flows/clear", `{}`); res.StatusCode != 200 || store.Len() != 0 {
		t.Fatalf("always must hold for clear_flows: %d", res.StatusCode)
	}
	got = ask("/api/proxy", `{"intercept":"off"}`)
	asked = next("approval.asked")
	if asked["pending"].(map[string]any)["action"] != "set_interception" {
		t.Fatalf("always for one tool must not cover another: %v", asked)
	}
	answer(asked["id"].(string), "deny")
	<-got
}

func TestAgentKeyReachesOnlyTheMCPRoutes(t *testing.T) {
	srv, _, _ := newTest(t)
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/flows", ""}, {"GET", "/api/hosts", ""}, {"GET", "/api/proxy", ""}, {"GET", "/api/ca", ""},
	} {
		if res := asAgent(t, srv, c.method, c.path, c.body); res.StatusCode != 200 {
			t.Errorf("%s %s: %d", c.method, c.path, res.StatusCode)
		}
	}
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/approvals", ""}, {"GET", "/api/sessions", ""}, {"GET", "/api/upstream", ""}, {"GET", "/api/terminal", ""},
		{"POST", "/api/window/key", ""}, {"PUT", "/api/rules", `{"rules":[]}`}, {"POST", "/api/sysproxy", `{"enabled":true}`},
		{"POST", "/api/quit", ""}, {"GET", "/api/export/har?secrets=1", ""}, {"HEAD", "/api/export/har", ""}, {"GET", "/api/flows/1/messages", ""}, {"POST", "/api/proxy", `{"intercept":"on","passthrough":[]}`},
	} {
		res := asAgent(t, srv, c.method, c.path, c.body)
		if res.StatusCode != http.StatusForbidden && res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s %s with the agents' key: %d", c.method, c.path, res.StatusCode)
		}
	}
	// the agents' key from a browser page is refused outright
	if res := do(t, srv, "GET", "/api/flows", "", map[string]string{"Authorization": "Bearer " + testAgentKey, "Sec-Fetch-Site": "same-origin"}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("agent key from a page: %d", res.StatusCode)
	}
}

func TestWindowKeyIsClaimedOncePerRun(t *testing.T) {
	store := flow.NewStore(10)
	const code = "c0dec0dec0dec0dec0dec0dec0dec0de"
	h := Handler(Deps{Addr: "127.0.0.1:8760", Token: testToken, ClaimCode: code, Store: store, Proxy: &fakeProxy{}, CA: fakeCA{}, Machine: &fakeMachine{ch: make(chan machine.Snapshot, 1)}, Dist: fstest.MapFS{}})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	page := map[string]string{WindowHeader: "", "Sec-Fetch-Site": "same-origin"}
	body := `{"claim":"` + code + `"}`
	if res := do(t, srv, "POST", "/api/window/key", body, map[string]string{WindowHeader: "", "Origin": "", "Sec-Fetch-Site": ""}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("a claim without the page's headers: %d", res.StatusCode)
	}
	// The session token and the page's headers are not enough: the claim code from the printed address is needed.
	for _, wrong := range []string{`{}`, `{"claim":""}`, `{"claim":"guess"}`} {
		if res := do(t, srv, "POST", "/api/window/key", wrong, page); res.StatusCode != http.StatusForbidden {
			t.Fatalf("a claim with %s: %d", wrong, res.StatusCode)
		}
	}
	first := decode(t, do(t, srv, "POST", "/api/window/key", body, page))
	key, _ := first["key"].(string)
	if len(key) < 32 {
		t.Fatalf("first claim: %v", first)
	}
	if res := do(t, srv, "POST", "/api/window/key", body, page); res.StatusCode != http.StatusConflict {
		t.Fatalf("second claim: %d", res.StatusCode)
	}
	if st := decode(t, do(t, srv, "GET", "/api/window/key", "", page)); st["claimed"] != true || st["second_claim"] != true || st["desktop"] != false {
		t.Fatalf("state: %v", st)
	}
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	if res := do(t, srv, "POST", "/api/flows/clear", "", map[string]string{WindowHeader: key}); res.StatusCode != 200 || store.Len() != 0 {
		t.Fatalf("the claimed key must be the window's: %d", res.StatusCode)
	}
}

func TestDesktopWindowKeyClosesTheClaim(t *testing.T) {
	srv, _, _ := newTest(t)
	if res := do(t, srv, "POST", "/api/window/key", "", map[string]string{WindowHeader: ""}); res.StatusCode != http.StatusNotFound {
		t.Fatalf("claim with a delivered key: %d", res.StatusCode)
	}
}

func TestDesktopQuitNeedsTheWindowKey(t *testing.T) {
	srv, _, _ := newTest(t) // newTest's window key is delivered, as the desktop app's is
	if res := do(t, srv, "POST", "/api/quit", "", map[string]string{WindowHeader: "", "Origin": ""}); res.StatusCode != http.StatusForbidden {
		t.Fatalf("token-only quit of a desktop run: %d", res.StatusCode)
	}
}

func TestAgentReadsFlowsWithCredentialsRedacted(t *testing.T) {
	srv, store, _ := newTest(t)
	store.Add(flow.Flow{ID: "ab", Kind: flow.KindHTTP, Request: flow.Message{Headers: []flow.Header{{Name: "Authorization", Value: "Bearer s3cret"}, {Name: "Accept", Value: "*/*"}}},
		Response: &flow.Message{Headers: []flow.Header{{Name: "Set-Cookie", Value: "sid=s3cret"}}}}.WithURL("http://a.example/"))
	res := asAgent(t, srv, "GET", "/api/flows/ab", "")
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || strings.Contains(string(raw), "s3cret") || !strings.Contains(string(raw), "*/*") {
		t.Fatalf("agent read: %d %s", res.StatusCode, raw)
	}
	if f, _ := store.Get("ab"); f.Request.Headers[0].Value != "Bearer s3cret" {
		t.Fatal("the stored flow must not change")
	}
	if res := do(t, srv, "GET", "/api/flows/ab", "", nil); res.StatusCode != 200 {
		t.Fatalf("window read: %d", res.StatusCode)
	} else if raw, _ := io.ReadAll(res.Body); !strings.Contains(string(raw), "s3cret") {
		t.Fatal("the window reads the flow as captured")
	}
}

func TestAgentEscapedPathIsRefusedBeforeAsking(t *testing.T) {
	srv, store, _ := newTest(t)
	windowStream(t, srv, testWindowKey)("hello")
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	if res := asAgent(t, srv, "POST", "/api/flows%2Fclear", `{}`); res.StatusCode != http.StatusForbidden {
		t.Fatalf("escaped path: %d", res.StatusCode)
	}
	if n := len(decode(t, do(t, srv, "GET", "/api/approvals", "", nil))["pending"].([]any)); n != 0 {
		t.Fatalf("an escaped path must not ask: %d waiting", n)
	}
}

func TestQuitStillTakesTheSessionToken(t *testing.T) {
	quit := make(chan struct{}, 1)
	h := Handler(Deps{Addr: "127.0.0.1:8760", Token: testToken, Store: flow.NewStore(1), Proxy: &fakeProxy{}, CA: fakeCA{}, Machine: &fakeMachine{}, Dist: fstest.MapFS{}, Quit: func() { quit <- struct{}{} }})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	if res := do(t, srv, "POST", "/api/quit", "", map[string]string{WindowHeader: "", "Origin": ""}); res.StatusCode/100 != 2 {
		t.Fatalf("quit from a newer formnet: %d", res.StatusCode)
	}
}

func TestHARExportTrailerListsRedactions(t *testing.T) {
	srv, store, _ := newTest(t)
	store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP, Method: "GET", Request: flow.Message{Headers: []flow.Header{{Name: "Authorization", Value: "Bearer abc"}}}}.WithURL("https://a.example/?token=abc"))
	res := do(t, srv, "GET", "/api/export/har", "", nil)
	defer res.Body.Close()
	var doc struct {
		Log struct {
			Comment string `json:"comment"`
		} `json:"log"`
	}
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	var r flow.Redactions
	if err := json.Unmarshal([]byte(res.Trailer.Get(RedactedTrailer)), &r); err != nil {
		t.Fatalf("trailer %q: %v", res.Trailer.Get(RedactedTrailer), err)
	}
	if len(r.Headers) != 1 || r.Headers[0] != "Authorization" || len(r.Query) != 1 || !strings.Contains(doc.Log.Comment, "query fields: token") {
		t.Fatalf("%+v %s", r, doc.Log.Comment)
	}
}
