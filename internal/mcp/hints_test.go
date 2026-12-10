package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryToolDeclaresAllFourHintsAndATitle(t *testing.T) {
	for _, d := range Definitions() {
		name := d["name"].(string)
		ann := d["annotations"].(map[string]any)
		for _, h := range []string{"readOnlyHint", "destructiveHint", "idempotentHint", "openWorldHint"} {
			if _, ok := ann[h].(bool); !ok {
				t.Errorf("%s: %s is not declared as a boolean", name, h)
			}
		}
		if ann["readOnlyHint"] == true && ann["destructiveHint"] == true {
			t.Errorf("%s is read-only and destructive", name)
		}
		if title, _ := d["title"].(string); title == "" || title == name || ann["title"] != title {
			t.Errorf("%s: title %q", name, title)
		}
		if d["inputSchema"].(map[string]any)["additionalProperties"] != false {
			t.Errorf("%s: inputSchema allows unknown arguments", name)
		}
	}
}

func TestFileWritingAndSettingToolsAreDestructive(t *testing.T) {
	for _, d := range Definitions() {
		switch d["name"] {
		case "export_har", "clear_flows", "set_interception", "set_passthrough":
			if d["annotations"].(map[string]any)["destructiveHint"] != true {
				t.Errorf("%s must be destructive", d["name"])
			}
		}
	}
}

func TestUnknownArgumentNamesWhatTheToolTakes(t *testing.T) {
	r := newRig(t)
	_, msg := r.call(t, "list_hosts", `{"path":"/etc"}`)
	if !strings.Contains(msg, `unknown argument "path"`) || !strings.Contains(msg, "q, limit") {
		t.Fatalf("got %q", msg)
	}
}

func TestMCPUsesTheAgentsKeyNotTheSessionToken(t *testing.T) {
	r := newRig(t)
	if err := os.Remove(filepath.Join(r.data, "agent-token")); err != nil {
		t.Fatal(err)
	}
	if _, msg := r.call(t, "list_hosts", `{}`); !strings.Contains(msg, "agent-token") {
		t.Fatalf("with only the session token on disk the MCP must not reach FormNET: %q", msg)
	}
}
