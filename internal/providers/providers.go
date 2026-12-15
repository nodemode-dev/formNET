// Package providers is the family's language model provider setting
// (CONTRACTS.md C2) and the one call FormNET's assistant panel makes: a chat
// turn with the window's commands offered as tools. The setting lives in
// settings.json under "providers" and "assistant"; keys live only in the key
// store (internal/formsecrets) under each entry's key_ref, are sent only to
// that entry's base URL, and never appear in an answer, a log or an error.
//
// Routes (window key only, server.windowOnlyRead):
//
//	GET  /api/providers                  {providers, assistant, presets, keys: {store, backend}, has_key: {id: bool}, error}
//	PUT  /api/providers                  {providers, assistant}: the whole setting, validated, kept in settings.json
//	PUT  /api/providers/{id}/key         {"key"}: sets the entry's key; "" removes it
//	GET  /api/providers/{id}/models      the entry's model list: {models: [{id, messages}]}
//	POST /api/assistant                  {messages, tools}: one turn with the active provider: {text, tool_calls}
package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-dev/formnet/internal/formsecrets"
	"github.com/nodemode-dev/formnet/internal/settings"
)

// Preset is one ready-made provider.
type Preset struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Local   bool   `json:"local"`
}

// Presets are the C2 table, in its order.
var Presets = []Preset{
	{ID: "opencode-zen", Name: "OpenCode", BaseURL: "https://opencode.ai/inference/openai/v1"},
	{ID: "opencode-go", Name: "OpenCode Go", BaseURL: "https://opencode.ai/zen/go/v1"},
	{ID: "anthropic", Name: "Anthropic", BaseURL: "https://api.anthropic.com/v1"},
	{ID: "openai", Name: "OpenAI", BaseURL: "https://api.openai.com/v1"},
	{ID: "xai", Name: "xAI", BaseURL: "https://api.x.ai/v1"},
	{ID: "google", Name: "Google", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai"},
	{ID: "openrouter", Name: "OpenRouter", BaseURL: "https://openrouter.ai/api/v1"},
	{ID: "ollama", Name: "Ollama", BaseURL: "http://127.0.0.1:11434/v1", Local: true},
	{ID: "lmstudio", Name: "LM Studio", BaseURL: "http://127.0.0.1:1234/v1", Local: true},
}

const (
	opencodeInference = "https://opencode.ai/inference/"
	opencodeModels    = "https://opencode.ai/inference/v1/models"
	opencodeMessages  = "https://opencode.ai/inference/anthropic/v1/messages"
	maxCustom         = 20
	maxBody           = 8 << 20
)

// KeyRef is the key store name of an entry's key.
func KeyRef(id string) string { return "provider:" + id }

func preset(id string) (Preset, bool) {
	for _, p := range Presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// Service holds the setting and talks to the providers.
type Service struct {
	file   *settings.File
	keys   *formsecrets.Store
	client *http.Client
	keyErr error

	mu       sync.Mutex
	messages map[string]map[string]bool // base URL -> model -> served on Messages
}

// New makes the service. keyErr is why the key store could not be opened; it
// is reported on every call that needs a key.
func New(file *settings.File, keys *formsecrets.Store, keyErr error) *Service {
	return &Service{file: file, keys: keys, keyErr: keyErr, client: &http.Client{Timeout: 120 * time.Second, Transport: &http.Transport{Proxy: nil}}, messages: map[string]map[string]bool{}}
}

// Setting is the stored setting with every preset present, in the table's
// order, then the custom entries.
func (s *Service) Setting() (settings.Providers, settings.Assistant) {
	cur := s.file.Current()
	var saved settings.Providers
	if cur.Providers != nil {
		saved = *cur.Providers
	}
	out := settings.Providers{Active: saved.Active, List: []settings.ProviderEntry{}}
	byID := map[string]settings.ProviderEntry{}
	for _, e := range saved.List {
		byID[e.ID] = e
	}
	for _, p := range Presets {
		e := settings.ProviderEntry{ID: p.ID, Kind: "preset", Name: p.Name, BaseURL: p.BaseURL, KeyRef: KeyRef(p.ID)}
		if had, ok := byID[p.ID]; ok {
			e.Model = had.Model
			if p.Local && had.BaseURL != "" {
				e.BaseURL = had.BaseURL
			}
			if p.ID == "opencode-zen" && strings.TrimRight(had.BaseURL, "/") == "https://opencode.ai/zen/v1" {
				e.BaseURL = had.BaseURL
			}
		}
		out.List = append(out.List, e)
	}
	for _, e := range saved.List {
		if e.Kind == "custom" {
			e.KeyRef = KeyRef(e.ID)
			out.List = append(out.List, e)
		}
	}
	if _, ok := find(out, out.Active); !ok {
		out.Active = ""
	}
	a := settings.Assistant{}
	if cur.Assistant != nil {
		a = *cur.Assistant
	}
	return out, a
}

func find(p settings.Providers, id string) (settings.ProviderEntry, bool) {
	for _, e := range p.List {
		if e.ID == id {
			return e, true
		}
	}
	return settings.ProviderEntry{}, false
}

// Save validates and keeps the whole setting.
func (s *Service) Save(in settings.Providers, a settings.Assistant) error {
	out := settings.Providers{Active: in.Active, List: []settings.ProviderEntry{}}
	seen := map[string]bool{}
	custom := 0
	for _, e := range in.List {
		e.ID, e.Name, e.BaseURL, e.Model = strings.TrimSpace(e.ID), strings.TrimSpace(e.Name), strings.TrimRight(strings.TrimSpace(e.BaseURL), "/"), strings.TrimSpace(e.Model)
		if e.ID == "" || seen[e.ID] || len(e.ID) > 64 || strings.ContainsAny(e.ID, " /\\:") {
			return fmt.Errorf("each provider needs its own id of at most 64 characters without spaces, slashes or colons")
		}
		seen[e.ID] = true
		if len(e.Name) > 80 || len(e.Model) > 200 {
			return fmt.Errorf("a provider's name is at most 80 characters and its model at most 200")
		}
		p, isPreset := preset(e.ID)
		switch {
		case isPreset:
			e.Kind, e.Name = "preset", p.Name
			if !p.Local && !(p.ID == "opencode-zen" && e.BaseURL == "https://opencode.ai/zen/v1") {
				e.BaseURL = p.BaseURL
			}
		case e.Kind == "custom":
			custom++
			if custom > maxCustom {
				return fmt.Errorf("at most %d providers of your own", maxCustom)
			}
			if e.Name == "" {
				return fmt.Errorf("a provider of your own needs a name")
			}
		default:
			return fmt.Errorf("%q is not a preset; a provider of your own has kind custom", e.ID)
		}
		if err := checkBase(e.BaseURL); err != nil {
			return fmt.Errorf("%s: %w", e.Name, err)
		}
		e.KeyRef = KeyRef(e.ID)
		out.List = append(out.List, e)
	}
	if out.Active != "" && !seen[out.Active] {
		return fmt.Errorf("the active provider %q is not in the list", out.Active)
	}
	return s.file.SetProviders(out, a)
}

func checkBase(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return errors.New("the base URL must be an http:// or https:// address without a user name")
	}
	return nil
}

// HasKey says which entries have a key stored.
func (s *Service) HasKey(p settings.Providers) (map[string]bool, error) {
	out := map[string]bool{}
	if s.keys == nil {
		return out, s.keyErr
	}
	names, err := s.keys.Names()
	if err != nil {
		return out, err
	}
	have := map[string]bool{}
	for _, n := range names {
		have[n] = true
	}
	for _, e := range p.List {
		out[e.ID] = have[KeyRef(e.ID)]
	}
	return out, nil
}

// SetKey stores an entry's key, or removes it when key is "".
func (s *Service) SetKey(id, key string) error {
	p, _ := s.Setting()
	if _, ok := find(p, id); !ok {
		return fmt.Errorf("no provider %q", id)
	}
	if s.keys == nil {
		return s.keyErr
	}
	key = strings.TrimSpace(key)
	if len(key) > 4096 || strings.ContainsAny(key, "\r\n") {
		return errors.New("a key is one line of at most 4096 characters")
	}
	if key == "" {
		return s.keys.Delete(KeyRef(id))
	}
	return s.keys.Set(KeyRef(id), key)
}

func (s *Service) key(id string) (string, error) {
	if s.keys == nil {
		return "", s.keyErr
	}
	v, _, err := s.keys.Get(KeyRef(id))
	return v, err
}

// ProviderError is a provider's refusal, in words fit to show: never a key.
type ProviderError struct{ Message string }

func (e *ProviderError) Error() string { return e.Message }

func (s *Service) send(ctx context.Context, method, target string, header http.Header, body any) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, rd)
	if err != nil {
		return nil, err
	}
	req.Header = header
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, &ProviderError{Message: "the provider could not be reached at " + hostOf(target)}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, &ProviderError{Message: "the provider's answer was cut off"}
	}
	if resp.StatusCode/100 != 2 {
		return nil, &ProviderError{Message: fmt.Sprintf("the provider answered %d: %s", resp.StatusCode, said(raw))}
	}
	return raw, nil
}

func hostOf(target string) string {
	if u, err := url.Parse(target); err == nil {
		return u.Host
	}
	return "its address"
}

// said is the provider's own error sentence, cut short.
func said(raw []byte) string {
	var e struct {
		Error   any    `json:"error"`
		Message string `json:"message"`
	}
	text := ""
	if json.Unmarshal(raw, &e) == nil {
		switch v := e.Error.(type) {
		case string:
			text = v
		case map[string]any:
			text, _ = v["message"].(string)
		}
		if text == "" {
			text = e.Message
		}
	}
	if text == "" {
		text = strings.TrimSpace(string(raw))
	}
	if r := []rune(text); len(r) > 300 {
		text = string(r[:300])
	}
	if text == "" {
		return "no reason given"
	}
	return text
}

func anthropicPreset(e settings.ProviderEntry) bool { return e.ID == "anthropic" }

func zen(e settings.ProviderEntry) bool { return e.ID == "opencode-zen" }

func headers(e settings.ProviderEntry, key string, messages bool) http.Header {
	h := http.Header{}
	if messages {
		h.Set("anthropic-version", "2023-06-01")
	}
	if key == "" {
		return h
	}
	if anthropicPreset(e) {
		h.Set("x-api-key", key)
	} else {
		h.Set("Authorization", "Bearer "+key)
	}
	return h
}

// Model is one entry of a provider's model list.
type Model struct {
	ID       string `json:"id"`
	Messages bool   `json:"messages"`
}

// Models asks an entry for its model list.
func (s *Service) Models(ctx context.Context, id string) ([]Model, error) {
	p, _ := s.Setting()
	e, ok := find(p, id)
	if !ok {
		return nil, fmt.Errorf("no provider %q", id)
	}
	key, err := s.key(id)
	if err != nil {
		return nil, err
	}
	target := e.BaseURL + "/models"
	if zen(e) && strings.HasPrefix(e.BaseURL, opencodeInference) {
		target = opencodeModels
	}
	raw, err := s.send(ctx, http.MethodGet, target, headers(e, key, anthropicPreset(e)), nil)
	if err != nil {
		return nil, err
	}
	var page struct {
		Data   []map[string]any `json:"data"`
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, &ProviderError{Message: "the provider's model list is not JSON"}
	}
	rows := append(page.Data, page.Models...)
	listed := map[string]bool{}
	out := []Model{}
	for _, row := range rows {
		mid, _ := row["id"].(string)
		if mid == "" {
			mid, _ = row["name"].(string)
		}
		if mid == "" {
			continue
		}
		m := Model{ID: strings.TrimPrefix(mid, "models/"), Messages: anthropicPreset(e) || (zen(e) && saysMessages(row))}
		listed[m.ID] = m.Messages
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	s.mu.Lock()
	s.messages[e.BaseURL] = listed
	s.mu.Unlock()
	return out, nil
}

func saysMessages(row map[string]any) bool {
	if row["recommended_api"] == "messages" || row["api"] == "messages" {
		return true
	}
	if api, ok := row["api"].(map[string]any); ok {
		if _, has := api["messages"]; has {
			return true
		}
	}
	for _, k := range []string{"owned_by", "provider", "type", "format", "npm"} {
		if v, ok := row[k].(string); ok && strings.Contains(strings.ToLower(v), "anthropic") {
			return true
		}
	}
	return false
}

// wire is how a model is spoken to: chat (chat completions), responses or messages.
func (s *Service) wire(ctx context.Context, e settings.ProviderEntry) string {
	if anthropicPreset(e) {
		return "messages"
	}
	if !zen(e) {
		return "chat"
	}
	if strings.HasPrefix(e.Model, "gpt-") {
		return "responses"
	}
	s.mu.Lock()
	listed, ok := s.messages[e.BaseURL]
	s.mu.Unlock()
	if !ok {
		if _, err := s.Models(ctx, e.ID); err == nil {
			s.mu.Lock()
			listed = s.messages[e.BaseURL]
			s.mu.Unlock()
		}
	}
	if listed[e.Model] {
		return "messages"
	}
	return "chat"
}
