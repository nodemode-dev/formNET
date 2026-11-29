package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/nodemode-dev/formnet/internal/flow"
	"github.com/nodemode-dev/formnet/internal/machine"
)

func noticesServer(t *testing.T, text []byte) *httptest.Server {
	t.Helper()
	h := Handler(Deps{Addr: "127.0.0.1:8760", Token: testToken, Store: flow.NewStore(10), Proxy: &fakeProxy{}, CA: fakeCA{}, Machine: &fakeMachine{ch: make(chan machine.Snapshot, 1)}, Dist: fstest.MapFS{}, ThirdParty: text})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func TestTheNoticesAreServedAsPlainTextWithTheToken(t *testing.T) {
	srv := noticesServer(t, []byte("FormNET third-party notices\n"))
	res := do(t, srv, http.MethodGet, "/api/notices", "", nil)
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || string(body) != "FormNET third-party notices\n" {
		t.Fatalf("status %d, body %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Fatalf("content type %q", got)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("cache control %q", got)
	}
}

func TestTheNoticesNeedTheToken(t *testing.T) {
	srv := noticesServer(t, []byte("text"))
	res := bare(t, srv, http.MethodGet, "/api/notices", nil)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d without the token", res.StatusCode)
	}
}

func TestABuildWithoutTheNoticesAnswersNotFound(t *testing.T) {
	srv := noticesServer(t, nil)
	res := do(t, srv, http.MethodGet, "/api/notices", "", nil)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", res.StatusCode)
	}
}
