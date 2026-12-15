package providers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/nodemode-dev/formnet/internal/settings"
)

// Message is one turn of the conversation, in chat completions' shape.
type Message struct {
	Role       string     `json:"role"` // user, assistant or tool
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall is the model asking to run one of the window's commands.
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool is one of the window's commands offered to the model.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// Reply is the model's answer: words, commands to run, or both.
type Reply struct {
	Text      string     `json:"text"`
	ToolCalls []ToolCall `json:"tool_calls"`
	Provider  string     `json:"provider"`
	Model     string     `json:"model"`
}

const instructions = "You are the assistant inside FormNET, a network inspector: an intercepting HTTP(S) proxy with a local root certificate, the flows it records, a per-host summary and the computer's open connections. You act only through the tools, which are the commands of FormNET's own menus; each runs in the window the person is looking at. Run a command only when the person asks for what it does. Answer briefly, in the person's language. Never invent flows, hosts or numbers you have not been shown."

var toolName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func check(msgs []Message, tools []Tool) error {
	if len(msgs) == 0 || len(msgs) > 200 || len(tools) > 128 {
		return errors.New("a turn needs 1 to 200 messages and at most 128 tools")
	}
	for _, m := range msgs {
		if m.Role != "user" && m.Role != "assistant" && m.Role != "tool" {
			return errors.New("a message's role is user, assistant or tool")
		}
	}
	for _, t := range tools {
		if !toolName.MatchString(t.Name) {
			return errors.New("a tool's name is 1 to 64 letters, digits, dashes or underscores")
		}
	}
	return nil
}

func schema(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || string(raw) == "null" {
		return json.RawMessage(`{"type":"object","properties":{}}`)
	}
	return raw
}

// Turn sends the conversation to the active provider.
func (s *Service) Turn(ctx context.Context, msgs []Message, tools []Tool) (Reply, error) {
	if err := check(msgs, tools); err != nil {
		return Reply{}, err
	}
	p, a := s.Setting()
	if !a.Enabled {
		return Reply{}, errors.New("the assistant is off; turn it on in Preferences, Assistant")
	}
	e, ok := find(p, p.Active)
	if !ok {
		return Reply{}, errors.New("no provider is chosen; choose one in Preferences, Assistant")
	}
	if e.Model == "" {
		return Reply{}, errors.New("the provider has no model chosen; choose one in Preferences, Assistant")
	}
	key, err := s.key(e.ID)
	if err != nil {
		return Reply{}, err
	}
	var out Reply
	switch s.wire(ctx, e) {
	case "messages":
		out, err = s.viaMessages(ctx, e, key, msgs, tools)
	case "responses":
		out, err = s.viaResponses(ctx, e, key, msgs, tools)
	default:
		out, err = s.viaChat(ctx, e, key, msgs, tools)
	}
	out.Provider, out.Model = e.Name, e.Model
	if out.ToolCalls == nil {
		out.ToolCalls = []ToolCall{}
	}
	return out, err
}

func (s *Service) viaChat(ctx context.Context, e settings.ProviderEntry, key string, msgs []Message, tools []Tool) (Reply, error) {
	type fn struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	}
	type call struct {
		ID       string `json:"id"`
		Type     string `json:"type"`
		Function fn     `json:"function"`
	}
	type msg struct {
		Role       string `json:"role"`
		Content    string `json:"content"`
		ToolCalls  []call `json:"tool_calls,omitempty"`
		ToolCallID string `json:"tool_call_id,omitempty"`
	}
	body := map[string]any{"model": e.Model}
	list := []msg{{Role: "system", Content: instructions}}
	for _, m := range msgs {
		x := msg{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID}
		for _, c := range m.ToolCalls {
			x.ToolCalls = append(x.ToolCalls, call{ID: c.ID, Type: "function", Function: fn{Name: c.Name, Arguments: c.Arguments}})
		}
		list = append(list, x)
	}
	body["messages"] = list
	if len(tools) > 0 {
		offered := []map[string]any{}
		for _, t := range tools {
			offered = append(offered, map[string]any{"type": "function", "function": map[string]any{"name": t.Name, "description": t.Description, "parameters": schema(t.Parameters)}})
		}
		body["tools"] = offered
	}
	raw, err := s.send(ctx, http.MethodPost, e.BaseURL+"/chat/completions", headers(e, key, false), body)
	if err != nil {
		return Reply{}, err
	}
	var got struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []call `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(raw, &got) != nil || len(got.Choices) == 0 {
		return Reply{}, &ProviderError{Message: "the provider's answer had no message"}
	}
	m := got.Choices[0].Message
	out := Reply{Text: m.Content}
	for _, c := range m.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, ToolCall{ID: c.ID, Name: c.Function.Name, Arguments: c.Function.Arguments})
	}
	return out, nil
}

func (s *Service) viaResponses(ctx context.Context, e settings.ProviderEntry, key string, msgs []Message, tools []Tool) (Reply, error) {
	input := []map[string]any{}
	for _, m := range msgs {
		switch m.Role {
		case "tool":
			input = append(input, map[string]any{"type": "function_call_output", "call_id": m.ToolCallID, "output": m.Content})
		case "assistant":
			if m.Content != "" {
				input = append(input, map[string]any{"role": "assistant", "content": m.Content})
			}
			for _, c := range m.ToolCalls {
				input = append(input, map[string]any{"type": "function_call", "call_id": c.ID, "name": c.Name, "arguments": c.Arguments})
			}
		default:
			input = append(input, map[string]any{"role": "user", "content": m.Content})
		}
	}
	body := map[string]any{"model": e.Model, "instructions": instructions, "input": input, "store": false}
	if len(tools) > 0 {
		offered := []map[string]any{}
		for _, t := range tools {
			offered = append(offered, map[string]any{"type": "function", "name": t.Name, "description": t.Description, "parameters": schema(t.Parameters)})
		}
		body["tools"] = offered
	}
	raw, err := s.send(ctx, http.MethodPost, e.BaseURL+"/responses", headers(e, key, false), body)
	if err != nil {
		return Reply{}, err
	}
	var got struct {
		Output []struct {
			Type      string `json:"type"`
			CallID    string `json:"call_id"`
			Name      string `json:"name"`
			Arguments string `json:"arguments"`
			Content   []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if json.Unmarshal(raw, &got) != nil {
		return Reply{}, &ProviderError{Message: "the provider's answer is not JSON"}
	}
	out := Reply{}
	var text []string
	for _, item := range got.Output {
		switch item.Type {
		case "function_call":
			out.ToolCalls = append(out.ToolCalls, ToolCall{ID: item.CallID, Name: item.Name, Arguments: item.Arguments})
		case "message":
			for _, c := range item.Content {
				if c.Type == "output_text" {
					text = append(text, c.Text)
				}
			}
		}
	}
	out.Text = strings.Join(text, "\n")
	return out, nil
}

func messagesURL(e settings.ProviderEntry) string {
	if zen(e) && strings.HasPrefix(e.BaseURL, opencodeInference) {
		return opencodeMessages
	}
	return e.BaseURL + "/messages"
}

func (s *Service) viaMessages(ctx context.Context, e settings.ProviderEntry, key string, msgs []Message, tools []Tool) (Reply, error) {
	type block = map[string]any
	type msg struct {
		Role    string  `json:"role"`
		Content []block `json:"content"`
	}
	list := []msg{}
	push := func(role string, b block) {
		if n := len(list); n > 0 && list[n-1].Role == role {
			list[n-1].Content = append(list[n-1].Content, b)
			return
		}
		list = append(list, msg{Role: role, Content: []block{b}})
	}
	for _, m := range msgs {
		switch m.Role {
		case "tool":
			push("user", block{"type": "tool_result", "tool_use_id": m.ToolCallID, "content": m.Content})
		case "assistant":
			if m.Content != "" {
				push("assistant", block{"type": "text", "text": m.Content})
			}
			for _, c := range m.ToolCalls {
				var args any = map[string]any{}
				if strings.TrimSpace(c.Arguments) != "" {
					_ = json.Unmarshal([]byte(c.Arguments), &args)
				}
				push("assistant", block{"type": "tool_use", "id": c.ID, "name": c.Name, "input": args})
			}
		default:
			push("user", block{"type": "text", "text": m.Content})
		}
	}
	body := map[string]any{"model": e.Model, "max_tokens": 4096, "system": instructions, "messages": list}
	if len(tools) > 0 {
		offered := []map[string]any{}
		for _, t := range tools {
			offered = append(offered, map[string]any{"name": t.Name, "description": t.Description, "input_schema": schema(t.Parameters)})
		}
		body["tools"] = offered
	}
	raw, err := s.send(ctx, http.MethodPost, messagesURL(e), headers(e, key, true), body)
	if err != nil {
		return Reply{}, err
	}
	var got struct {
		Content []struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
	}
	if json.Unmarshal(raw, &got) != nil {
		return Reply{}, &ProviderError{Message: "the provider's answer is not JSON"}
	}
	out := Reply{}
	var text []string
	for _, c := range got.Content {
		switch c.Type {
		case "text":
			text = append(text, c.Text)
		case "tool_use":
			out.ToolCalls = append(out.ToolCalls, ToolCall{ID: c.ID, Name: c.Name, Arguments: string(schemaArgs(c.Input))})
		}
	}
	out.Text = strings.Join(text, "\n")
	return out, nil
}

func schemaArgs(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}
