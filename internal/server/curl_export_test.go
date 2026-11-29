package server

import (
	"strings"
	"testing"
	"time"

	"github.com/nodemode-dev/formnet/internal/flow"
)

func TestCurlScriptKeepsFlowFieldsOnTheirOwnLines(t *testing.T) {
	f := flow.Flow{
		Kind:   flow.KindHTTP,
		Method: "GET\r\nEXTRA LINE",
		URL:    "https://api.example.com/\nextra line\r\n#",
		Start:  time.Unix(0, 0),
		Request: flow.Message{Headers: []flow.Header{
			{Name: "X-Name\nextra", Value: "v"},
		}},
	}
	for _, sh := range []string{"sh", "powershell", "cmd"} {
		out := curlScript(sh, []flow.Flow{f}, 0, false, time.Unix(0, 0))
		for _, line := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
			if strings.Contains(line, "\r") {
				t.Errorf("%s: a bare carriage return is left in %q", sh, line)
			}
			l := strings.ToLower(strings.TrimSpace(line))
			if strings.HasPrefix(l, "extra") || strings.HasPrefix(l, "#\n") {
				t.Errorf("%s: a flow field starts its own line %q\n%s", sh, line, out)
			}
		}
	}
}

func TestCurlCommentDropsControlCharacters(t *testing.T) {
	c := &curlWriter{shell: "sh"}
	c.comment("a\x0bb\x0cc\x00d")
	if got := c.b.String(); got != "# a b c d\n" {
		t.Fatalf("comment = %q", got)
	}
}

func TestPowerShellQuoteDoublesEveryKindOfSingleQuote(t *testing.T) {
	got := shell{name: "powershell"}.quote("a'b‘c’d‚e‛f")
	want := "'a''b‘‘c’’d‚‚e‛‛f'"
	if got != want {
		t.Fatalf("quote = %q, want %q", got, want)
	}
}

func TestCurlCmdArgumentDropsControlCharacters(t *testing.T) {
	c := &curlWriter{shell: "cmd"}
	if got := c.arg("a\x1ab\x00c\x7fd\te"); got != "\"a b c d\te\"" {
		t.Fatalf("arg = %q", got)
	}
}
