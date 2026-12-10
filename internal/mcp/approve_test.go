package mcp

import (
	"context"
	"encoding/json"

	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nodemode-dev/formnet/internal/approval"
	"github.com/nodemode-dev/formnet/internal/ca"
	"github.com/nodemode-dev/formnet/internal/flow"
	"github.com/nodemode-dev/formnet/internal/machine"
	"github.com/nodemode-dev/formnet/internal/proxy"
	"github.com/nodemode-dev/formnet/internal/server"
)

type stubProxy struct{ st proxy.Status }

func (p *stubProxy) Status() proxy.Status             { return p.st }
func (p *stubProxy) SetIntercept(on bool)             { p.st.Intercept = on }
func (p *stubProxy) SetPassthrough(patterns []string) { p.st.Passthrough = patterns }

type stubCA struct{}

func (stubCA) Info() ca.Info { return ca.Info{} }
func (stubCA) PEM() []byte   { return nil }

type stubMachine struct{}

func (stubMachine) Latest() machine.Snapshot                          { return machine.Snapshot{} }
func (stubMachine) Subscribe(context.Context) <-chan machine.Snapshot { return nil }

const (
	stubToken    = "0123456789abcdef0123456789abcdef"
	stubAgentKey = "fedcba9876543210fedcba9876543210"
)

type rig struct {
	mcp   *Server
	store *flow.Store
	px    *stubProxy
	desk  *approval.Desk
	data  string
}

// newRig runs a FormNET API on loopback with its endpoints file and token
// in a temporary data folder, and an MCP server pointed at it.
func newRig(t *testing.T) *rig {
	t.Helper()
	data := t.TempDir()
	srv := httptest.NewUnstartedServer(nil)
	r := &rig{store: flow.NewStore(100), px: &stubProxy{st: proxy.Status{Running: true}}, desk: approval.NewDesk(), data: data}
	r.desk.Wait = 5 * time.Second
	srv.Config.Handler = server.Handler(server.Deps{Addr: srv.Listener.Addr().String(), Token: stubToken, AgentKey: stubAgentKey, Store: r.store, Proxy: r.px, CA: stubCA{},
		Machine: stubMachine{}, Dist: fstest.MapFS{"index.html": {Data: []byte("x")}}, Approvals: r.desk})
	srv.Start()
	t.Cleanup(srv.Close)
	ep, _ := json.Marshal(map[string]any{"product": "formnet", "addr": srv.Listener.Addr().String()})
	if err := os.WriteFile(filepath.Join(data, endpointsFile), ep, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, "token"), []byte(stubToken), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(data, tokenFile), []byte(stubAgentKey), 0o600); err != nil {
		t.Fatal(err)
	}
	r.mcp = New(data, "dev", nil)
	return r
}

// window opens a listening window that answers every question with approve
// (once) or deny, and reports what it was asked.
func (r *rig) window(t *testing.T, approve bool) <-chan approval.Pending {
	answer := approval.AnswerDeny
	if approve {
		answer = approval.AnswerOnce
	}
	return r.answering(t, answer)
}

// answering opens a listening window that answers every question with answer.
func (r *rig) answering(t *testing.T, answer string) <-chan approval.Pending {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	events := r.desk.Subscribe(ctx)
	seen := make(chan approval.Pending, 8)
	go func() {
		for e := range events {
			if e.Type == approval.EventAsked {
				seen <- *e.Pending
				_, _ = r.desk.Decide(e.ID, answer)
			}
		}
	}()
	return seen
}

func (r *rig) call(t *testing.T, tool, args string) (map[string]any, string) {
	t.Helper()
	res := r.mcp.run(context.Background(), r.mcp.byName[tool], json.RawMessage(args))
	text := res["content"].([]map[string]any)[0]["text"].(string)
	if res["isError"] == true {
		return nil, text
	}
	out := map[string]any{}
	_ = json.Unmarshal([]byte(text), &out)
	return out, ""
}

func TestChangingToolsNeedTheWindow(t *testing.T) {
	r := newRig(t)
	r.store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	for _, c := range []struct{ tool, args string }{
		{"clear_flows", `{}`}, {"set_interception", `{"mode":"on"}`}, {"set_passthrough", `{"patterns":["*.apple.com"]}`}, {"export_har", `{"file_name":"a"}`},
	} {
		if _, msg := r.call(t, c.tool, c.args); !strings.Contains(msg, "no FormNET window is open") {
			t.Errorf("%s without a window: %q", c.tool, msg)
		}
	}
	if r.store.Len() != 1 || r.px.st.Intercept || r.px.st.Passthrough != nil {
		t.Fatal("nothing may change without the window")
	}
	if _, err := os.Stat(filepath.Join(r.data, exportsDir, "a.har")); err == nil {
		t.Fatal("no export may be written without the window")
	}
}

func TestDeclinedInTheWindowChangesNothing(t *testing.T) {
	r := newRig(t)
	r.store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	asked := r.window(t, false)
	if _, msg := r.call(t, "clear_flows", `{}`); !strings.Contains(msg, "declined") {
		t.Fatalf("got %q", msg)
	}
	if p := <-asked; p.Action != approval.ClearFlows || p.Flows != 1 || !strings.Contains(p.Client, "outside agent") {
		t.Fatalf("asked %+v", p)
	}
	if _, msg := r.call(t, "set_passthrough", `{"patterns":["*.apple.com"]}`); !strings.Contains(msg, "declined") {
		t.Fatalf("got %q", msg)
	}
	if p := <-asked; len(p.Patterns) != 1 || p.Patterns[0] != "*.apple.com" {
		t.Fatalf("asked %+v", p)
	}
	if r.store.Len() != 1 || r.px.st.Passthrough != nil {
		t.Fatal("a declined call must change nothing")
	}
}

func TestApprovedInTheWindowActs(t *testing.T) {
	r := newRig(t)
	r.store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP}.WithURL("http://a.example/"))
	asked := r.window(t, true)
	if out, msg := r.call(t, "clear_flows", `{}`); msg != "" || out["removed"].(float64) != 1 {
		t.Fatalf("%v %q", out, msg)
	}
	<-asked
	if _, msg := r.call(t, "set_interception", `{"mode":"on"}`); msg != "" || !r.px.st.Intercept {
		t.Fatalf("%q", msg)
	}
	if p := <-asked; p.Mode != "on" {
		t.Fatalf("asked %+v", p)
	}
	if r.store.Len() != 0 {
		t.Fatal("clear_flows approved must clear")
	}
}

func TestExportHARIsAlwaysRedacted(t *testing.T) {
	r := newRig(t)
	const secret = "tok-0b5e55ed"
	r.store.Add(flow.Flow{ID: "1", Kind: flow.KindHTTP, Method: "POST",
		Request: flow.Message{Headers: []flow.Header{{Name: "Authorization", Value: "Bearer " + secret}, {Name: "Cookie", Value: "sid=" + secret}},
			Body: []byte(`{"password":"` + secret + `"}`), ContentType: "application/json"},
	}.WithURL("https://a.example/login?access_token=" + secret))
	if _, msg := r.call(t, "export_har", `{"file_name":"a","include_secrets":true}`); !strings.Contains(msg, "always redacts") {
		t.Fatalf("include_secrets must be refused: %q", msg)
	}
	asked := r.window(t, true)
	out, msg := r.call(t, "export_har", `{"file_name":"a","host":"a.example"}`)
	if msg != "" {
		t.Fatal(msg)
	}
	if p := <-asked; p.Action != approval.ExportHAR || p.FileName != "a.har" || p.Filters["host"] != "a.example" {
		t.Fatalf("asked %+v", p)
	}
	raw, err := os.ReadFile(out["path"].(string))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), secret) {
		t.Fatalf("a secret reached the export:\n%s", raw)
	}
	red := out["redacted"].(map[string]any)
	if len(red["headers"].([]any)) != 2 || red["query"].([]any)[0] != "access_token" || red["body"].([]any)[0] != "password" || red["cookies"].([]any)[0] != "sid" {
		t.Fatalf("redacted: %v", red)
	}
}

func TestToolDescriptionsSayTheWindowAsks(t *testing.T) {
	for _, d := range Definitions() {
		name := d["name"].(string)
		desc := d["description"].(string)
		switch name {
		case "clear_flows", "set_interception", "set_passthrough", "export_har":
			if !strings.Contains(desc, "in its own window") {
				t.Errorf("%s does not say the window asks", name)
			}
		}
		if name == "export_har" {
			props := d["inputSchema"].(map[string]any)["properties"].(map[string]any)
			if _, ok := props["include_secrets"]; ok || !strings.Contains(desc, "always redacted") {
				t.Errorf("export_har must offer no way to keep secrets")
			}
		}
	}
}
