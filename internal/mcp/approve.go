package mcp

import (
	"context"
	"errors"

	"github.com/nodemode-dev/formnet/internal/approval"
)

// askClient names this server in the window's question.
const askClient = "formnet mcp"

// confirmNote is what every tool that asks tells the model about the window.
const confirmNote = " FormNET also asks the person in its own window before it acts, whatever the MCP host decided: the call waits up to two minutes for that answer, and nothing changes unless they accept. With no FormNET window open the call is refused; ask the person to open FormNET."

// approve asks the person in FormNET's window and returns nil only when
// they accepted. Every other answer, and a FormNET too old to ask, is a
// refusal that says nothing was done.
func approve(ctx context.Context, s *Server, req approval.Request) error {
	req.Client = askClient
	var answer struct {
		Outcome string `json:"outcome"`
	}
	err := s.ask(ctx, "/api/approvals", req, &answer)
	var te *toolError
	if errors.As(err, &te) && te.msg == "no such route" {
		return failf("This FormNET cannot ask in its window before an agent acts, so %s was not run. Update FormNET to the version of this MCP server.", req.Action)
	}
	if err != nil {
		return err
	}
	switch answer.Outcome {
	case approval.Approved:
		return nil
	case approval.Declined:
		return failf("The person declined %s in the FormNET window; nothing was changed. Do not ask again unless they say so.", req.Action)
	case approval.Timeout:
		return failf("Nobody answered in the FormNET window in time, so %s was not run and nothing was changed. Ask the person, then call again.", req.Action)
	case approval.Withdrawn:
		return context.Canceled
	}
	return failf("FormNET gave no answer for %s; nothing was changed.", req.Action)
}
