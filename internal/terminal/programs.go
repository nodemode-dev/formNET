package terminal

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// OllamaAddr is where Ollama listens unless OLLAMA_HOST says otherwise.
const OllamaAddr = "http://127.0.0.1:11434"

// programArgs are the arguments a program's tab starts with: Cursor's
// "cursor" command needs "agent", and Ollama runs the first local model (or
// lists none).
func programArgs(kind, path string) []string {
	name := strings.ToLower(filepath.Base(path))
	switch kind {
	case "cursor":
		if strings.TrimSuffix(name, filepath.Ext(name)) == "cursor" {
			return []string{"agent"}
		}
	case "ollama":
		if models := ollamaModels(); len(models) > 0 {
			return []string{"run", models[0]}
		}
		return []string{"list"}
	}
	return nil
}

func ollamaAddr() string {
	addr := strings.TrimSpace(os.Getenv("OLLAMA_HOST"))
	if addr == "" {
		return OllamaAddr
	}
	if !strings.Contains(addr, "://") {
		addr = "http://" + addr
	}
	return strings.TrimRight(addr, "/")
}

// ollamaModels asks the Ollama server for its local models; nil when none answers.
func ollamaModels() []string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ollamaAddr()+"/api/tags", nil)
	if err != nil {
		return nil
	}
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&tags) != nil {
		return nil
	}
	out := []string{}
	for _, m := range tags.Models {
		if m.Name != "" {
			out = append(out, m.Name)
		}
	}
	return out
}

// ollamaServer says whether an Ollama server answers at its address.
func ollamaServer() bool { return ollamaModels() != nil }
