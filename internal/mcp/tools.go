package mcp

import (
	"context"
	"strings"
)

// Class is how much a tool may change.
type Class string

const (
	// ReadOnly tools only read the running FormNET.
	ReadOnly Class = "read_only"
	// Confined tools write files, and only under <data>/exports.
	Confined Class = "writes_confined"
	// Approval tools change the recording or the proxy; a client should ask the person first.
	Approval Class = "approval_gated"
)

// Hints are a tool's four MCP annotations. They are made only by hints,
// which takes all four, so a tool cannot leave one to a default.
type Hints struct {
	ReadOnly, Destructive, Idempotent, OpenWorld bool
}

// hints declares a tool's annotations: read-only (nothing changes),
// destructive (a change the person cannot take back in FormNET: a file
// written, the recording cleared, a setting kept for the next start),
// idempotent (twice is the same as once) and open world (it reaches
// something outside this computer).
func hints(readOnly, destructive, idempotent, openWorld bool) *Hints {
	return &Hints{ReadOnly: readOnly, Destructive: destructive, Idempotent: idempotent, OpenWorld: openWorld}
}

// Tool is one MCP tool: its contract and the code behind it.
type Tool struct {
	Name        string
	Title       string
	Description string
	Class       Class
	Hints       *Hints
	Props       []prop
	Required    []string
	Output      map[string]any
	// Refused are argument names the tool once took or never will, with the sentence that refuses them.
	Refused map[string]string
	Run     func(ctx context.Context, s *Server, a args) (any, error)
}

// verify refuses, at load, a tool whose contract is incomplete or says two
// things at once.
func (t *Tool) verify() {
	switch {
	case t.Hints == nil:
		panic("mcp: tool " + t.Name + " declares no hints; use hints(readOnly, destructive, idempotent, openWorld)")
	case strings.TrimSpace(t.Title) == "" || t.Title == t.Name:
		panic("mcp: tool " + t.Name + " needs a human title")
	case t.Hints.ReadOnly && t.Hints.Destructive:
		panic("mcp: tool " + t.Name + " cannot be read-only and destructive")
	case t.Hints.ReadOnly != (t.Class == ReadOnly):
		panic("mcp: tool " + t.Name + " has a read-only hint that disagrees with its class")
	}
}

func (t *Tool) describe() map[string]any {
	ann := map[string]any{
		"title":           t.Title,
		"readOnlyHint":    t.Hints.ReadOnly,
		"destructiveHint": t.Hints.Destructive,
		"idempotentHint":  t.Hints.Idempotent,
		"openWorldHint":   t.Hints.OpenWorld,
	}
	return map[string]any{
		"name":         t.Name,
		"title":        t.Title,
		"description":  t.Description,
		"inputSchema":  inputSchema(t.Props, t.Required),
		"outputSchema": t.Output,
		"annotations":  ann,
	}
}

func registry() []*Tool {
	list := append(readTools(), writeTools()...)
	for _, t := range list {
		t.verify()
		t.Props = compile(t.Props)
	}
	return list
}

// Definitions are the tools as tools/list returns them, in a fixed order.
func Definitions() []map[string]any {
	list := registry()
	out := make([]map[string]any, len(list))
	for i, t := range list {
		out[i] = t.describe()
	}
	return out
}

// Classes names every tool's class, in the order tools/list returns them.
func Classes() []struct {
	Name  string
	Class Class
} {
	list := registry()
	out := make([]struct {
		Name  string
		Class Class
	}, len(list))
	for i, t := range list {
		out[i].Name, out[i].Class = t.Name, t.Class
	}
	return out
}

func obj(props map[string]any, required ...string) map[string]any {
	o := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		o["required"] = required
	}
	return o
}

func arr(items map[string]any) map[string]any { return map[string]any{"type": "array", "items": items} }

func typ(t, description string) map[string]any {
	return map[string]any{"type": t, "description": description}
}

func nullable(t, description string) map[string]any {
	return map[string]any{"type": []string{t, "null"}, "description": description}
}
