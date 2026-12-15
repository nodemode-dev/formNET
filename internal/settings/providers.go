package settings

// Providers is the family's providers setting (CONTRACTS.md C2) as kept in
// settings.json. It never holds a key: key_ref names the entry in the key
// store (internal/formsecrets).
type Providers struct {
	Active string          `json:"active"`
	List   []ProviderEntry `json:"list"`
}

// ProviderEntry is one preset or custom provider.
type ProviderEntry struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"` // preset or custom
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
	KeyRef  string `json:"key_ref"`
}

// Assistant is the assistant panel's switch, off unless the person turns it on.
type Assistant struct {
	Enabled bool `json:"enabled"`
}

// SetProviders keeps the providers setting and the assistant switch and writes the whole file.
func (f *File) SetProviders(p Providers, a Assistant) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	next := f.cur
	p.List = append([]ProviderEntry{}, p.List...)
	next.Providers = &p
	next.Assistant = &a
	return f.writeLocked(next)
}

// DropUpstreamPassword removes the plain upstream password once the key store holds it.
func (f *File) DropUpstreamPassword() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cur.Upstream == nil || f.cur.Upstream.Password == "" {
		return nil
	}
	next := f.cur
	u := *f.cur.Upstream
	u.Password = ""
	next.Upstream = &u
	return f.writeLocked(next)
}
