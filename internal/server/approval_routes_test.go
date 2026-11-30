package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/nodemode-dev/formnet/internal/flow"
)

func TestApprovalNeedsAnOpenWindow(t *testing.T) {
	srv, _, _ := newTest(t)
	res := do(t, srv, "POST", "/api/approvals", `{"action":"clear_flows","flows":3}`, nil)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("status %d", res.StatusCode)
	}
	if !strings.Contains(decode(t, res)["error"].(string), "window") {
		t.Fatal("the refusal must say a window is needed")
	}
}

func TestApprovalAskedOnTheStreamAndAnswered(t *testing.T) {
	srv, _, _ := newTest(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/stream?token="+testToken, nil)
	req.Host = "127.0.0.1:8760"
	stream, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	lines := bufio.NewScanner(stream.Body)
	next := func(event string) map[string]any {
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
	next("hello")
	answer := make(chan map[string]any, 1)
	go func() {
		answer <- decode(t, do(t, srv, "POST", "/api/approvals", `{"action":"set_passthrough","patterns":["*.apple.com"],"client":"formnet mcp"}`, nil))
	}()
	asked := next("approval.asked")
	id := asked["id"].(string)
	if p := asked["pending"].(map[string]any); p["action"] != "set_passthrough" || p["client"] != "formnet mcp" {
		t.Fatalf("asked: %v", asked)
	}
	list := decode(t, do(t, srv, "GET", "/api/approvals", "", nil))
	if len(list["pending"].([]any)) != 1 {
		t.Fatalf("list: %v", list)
	}
	if res := do(t, srv, "POST", "/api/approvals/"+id, `{"approve":true}`, nil); res.StatusCode != 200 {
		t.Fatalf("answer status %d", res.StatusCode)
	}
	if got := <-answer; got["approved"] != true || got["outcome"] != "approved" {
		t.Fatalf("answer: %v", got)
	}
	if done := next("approval.done"); done["outcome"] != "approved" {
		t.Fatalf("done: %v", done)
	}
	if res := do(t, srv, "POST", "/api/approvals/"+id, `{"approve":false}`, nil); res.StatusCode != http.StatusNotFound {
		t.Fatalf("a second answer: %d", res.StatusCode)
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
