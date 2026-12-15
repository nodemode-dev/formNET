// Package formsecrets is the family's shared key store (CONTRACTS.md C5,
// rules a to f), the Go form of form_secrets.py, call for call.
//
// Order: the OS keychain (macOS Keychain, Windows Credential Manager, a Linux
// Secret Service); only when no keychain answers, an AES-GCM sealed file in
// the data folder whose key file lives in the user config folder, never
// beside it. On Android the app hands in the data key it unwrapped with its
// Android Keystore key, and no key file is written. Values are never logged,
// never put in an environment, and never part of an error.
package formsecrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/nodemode-dev/formnet/internal/userfile"
	"github.com/zalando/go-keyring"
)

const (
	magic    = "FSS1"
	nonceLen = 12
	keyBytes = 32
	// FileName is the sealed file inside the data folder.
	FileName = "secrets.sealed"
	keyName  = "secrets.key"
	index    = ".names"
)

// Error means a stored secret or its key cannot be used. Its message never
// holds a value.
type Error struct{ msg string }

func (e *Error) Error() string { return e.msg }

func fail(format string, a ...any) error { return &Error{msg: fmt.Sprintf(format, a...)} }

// ConfigDir is the keychain-less place the OS offers for user config, where
// the sealed file's key lives.
func ConfigDir(appID string) string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("APPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(base, appID+"-keys")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", appID+"-keys")
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, appID)
}

func checkName(name string) error {
	bad := name == "" || strings.HasPrefix(name, ".")
	for _, c := range name {
		if c < 32 {
			bad = true
		}
	}
	if bad {
		return fail("a secret name must be a non-empty string without control characters, not starting with a dot")
	}
	return nil
}

type keychain interface {
	Get(service, user string) (string, error)
	Set(service, user, value string) error
	Delete(service, user string) error
}

type osKeychain struct{}

func (osKeychain) Get(s, u string) (string, error) { return keyring.Get(s, u) }
func (osKeychain) Set(s, u, v string) error        { return keyring.Set(s, u, v) }
func (osKeychain) Delete(s, u string) error        { return keyring.Delete(s, u) }

// errName is the kind of an error, never its text, which may quote a value.
func errName(err error) string { return fmt.Sprintf("%T", err) }

// Store is one app's key store.
type Store struct {
	appID   string
	dataDir string
	file    string
	keyFile string
	aad     []byte

	mu      sync.Mutex
	mode    string
	kr      keychain
	android []byte
}

// New makes the store. With androidKey (32 bytes) the store is the Android
// one: the sealed file only, sealed with that key. keyDir "" means ConfigDir.
func New(appID, dataDir string, androidKey []byte, keyDir string) (*Store, error) {
	if appID == "" || strings.ContainsAny(appID, `/\:`) {
		return nil, fail("the app id must be a plain non-empty name")
	}
	s := &Store{appID: appID, dataDir: dataDir, file: filepath.Join(dataDir, FileName), aad: []byte("form-secrets:" + appID)}
	if androidKey != nil {
		if len(androidKey) != keyBytes {
			return nil, fail("the Android data key must be 32 bytes")
		}
		s.android = append([]byte(nil), androidKey...)
		s.mode = "android"
		return s, nil
	}
	if keyDir == "" {
		keyDir = ConfigDir(appID)
	}
	s.keyFile = filepath.Join(keyDir, keyName)
	if same(filepath.Dir(s.keyFile), dataDir) {
		return nil, fail("the key folder and the data folder are the same; the key must live apart from the sealed file")
	}
	return s, nil
}

func same(a, b string) bool {
	ra, err := filepath.Abs(a)
	if err != nil {
		return false
	}
	rb, err := filepath.Abs(b)
	if err != nil {
		return false
	}
	if r, err := filepath.EvalSymlinks(ra); err == nil {
		ra = r
	}
	if r, err := filepath.EvalSymlinks(rb); err == nil {
		rb = r
	}
	return ra == rb
}

// Mode is where the secrets go: keychain, file or android.
func (s *Store) Mode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.modeLocked()
}

func (s *Store) modeLocked() string {
	if s.mode == "" {
		var kr keychain = osKeychain{}
		if _, err := kr.Get(s.appID, index); err != nil && !errors.Is(err, keyring.ErrNotFound) {
			kr = nil
		}
		s.kr = kr
		if kr != nil {
			s.mode = "keychain"
		} else {
			s.mode = "file"
		}
	}
	return s.mode
}

// Where is what the settings line says about where keys are kept.
func (s *Store) Where() map[string]string {
	switch s.Mode() {
	case "keychain":
		return map[string]string{"store": "system", "backend": keychainName()}
	case "android":
		return map[string]string{"store": "file", "backend": "encrypted file, its key in the Android Keystore"}
	}
	return map[string]string{"store": "file", "backend": "encrypted file readable only by you, its key in the user config folder"}
}

func keychainName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS Keychain"
	case "windows":
		return "Windows Credential Manager"
	}
	return "Secret Service"
}

func (s *Store) key(create bool) ([]byte, error) {
	if s.android != nil {
		return s.android, nil
	}
	raw, err := os.ReadFile(s.keyFile)
	if errors.Is(err, fs.ErrNotExist) {
		if !create {
			return nil, nil
		}
		if exists(s.file) {
			return nil, fail("the key file %s is missing, so the sealed secrets in %s cannot be opened; restore the key file or remove the sealed file to start over", s.keyFile, s.file)
		}
		fresh := make([]byte, keyBytes)
		if _, err := rand.Read(fresh); err != nil {
			return nil, fail("no random key could be made (%s)", errName(err))
		}
		if err := writeExclusive(s.keyFile, fresh); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, fail("the key file %s cannot be written (%s)", s.keyFile, errName(err))
		}
		return s.key(false)
	}
	if err != nil {
		return nil, fail("the key file %s cannot be read (%s)", s.keyFile, errName(err))
	}
	if len(raw) != keyBytes {
		return nil, fail("the key file %s is not a 32-byte key; it was left as it is", s.keyFile)
	}
	return raw, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func privateDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)
	return nil
}

func writeExclusive(path string, data []byte) error {
	if err := privateDir(filepath.Dir(path)); err != nil {
		return err
	}
	f, err := userfile.Create(path)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func (s *Store) readMap() (map[string]string, error) {
	blob, err := os.ReadFile(s.file)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fail("the sealed file %s cannot be read (%s)", s.file, errName(err))
	}
	key, err := s.key(false)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, fail("the key file %s is missing, so the sealed secrets in %s cannot be opened", s.keyFile, s.file)
	}
	if len(blob) < len(magic)+nonceLen+16 || !strings.HasPrefix(string(blob[:len(magic)]), magic) {
		return nil, fail("the sealed file %s is damaged", s.file)
	}
	gcm, err := aead(key)
	if err != nil {
		return nil, err
	}
	body := blob[len(magic):]
	plain, err := gcm.Open(nil, body[:nonceLen], body[nonceLen:], s.aad)
	if err != nil {
		return nil, fail("the sealed file %s does not open with its key; nothing was changed", s.file)
	}
	found := map[string]string{}
	if err := json.Unmarshal(plain, &found); err != nil || found == nil {
		return nil, fail("the sealed file %s opened but holds no valid map", s.file)
	}
	return found, nil
}

func aead(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fail("the data key cannot be used (%s)", errName(err))
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fail("the data key cannot be used (%s)", errName(err))
	}
	return gcm, nil
}

func (s *Store) writeMap(values map[string]string) error {
	key, err := s.key(true)
	if err != nil {
		return err
	}
	gcm, err := aead(key)
	if err != nil {
		return err
	}
	nonce := make([]byte, nonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return fail("no nonce could be made (%s)", errName(err))
	}
	plain, err := json.Marshal(values)
	if err != nil {
		return fail("the secrets could not be written (%s)", errName(err))
	}
	blob := append(append([]byte(magic), nonce...), gcm.Seal(nil, nonce, plain, s.aad)...)
	if err := privateDir(filepath.Dir(s.file)); err != nil {
		return fail("the sealed file %s cannot be written (%s)", s.file, errName(err))
	}
	if err := userfile.Write(s.file, blob); err != nil {
		return fail("the sealed file %s cannot be written (%s)", s.file, errName(err))
	}
	_ = os.Chmod(s.file, 0o600)
	return nil
}

// fileChange sets one name in the sealed file, or removes it when value is nil.
func (s *Store) fileChange(name string, value *string) error {
	values, err := s.readMap()
	if err != nil {
		return err
	}
	if value == nil {
		if _, ok := values[name]; !ok {
			return nil
		}
		delete(values, name)
	} else {
		values[name] = *value
	}
	return s.writeMap(values)
}

func (s *Store) indexNames() ([]string, error) {
	raw, err := s.kr.Get(s.appID, index)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return nil, fail("the system keychain did not answer (%s)", errName(err))
	}
	var found []string
	if raw != "" && json.Unmarshal([]byte(raw), &found) != nil {
		found = nil
	}
	return sortedSet(found), nil
}

func (s *Store) indexPut(names []string) error {
	raw, _ := json.Marshal(sortedSet(names))
	return s.kr.Set(s.appID, index, string(raw))
}

func sortedSet(names []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// Get is the stored value, or "" and false when there is none. An error is
// never "no key".
func (s *Store) Get(name string) (string, bool, error) {
	if err := checkName(name); err != nil {
		return "", false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getLocked(name)
}

func (s *Store) getLocked(name string) (string, bool, error) {
	if s.modeLocked() != "keychain" {
		values, err := s.readMap()
		if err != nil {
			return "", false, err
		}
		v, ok := values[name]
		return v, ok, nil
	}
	value, err := s.kr.Get(s.appID, name)
	if err == nil {
		return value, true, nil
	}
	if !errors.Is(err, keyring.ErrNotFound) {
		return "", false, fail("the system keychain did not answer for %q (%s)", name, errName(err))
	}
	if !exists(s.file) {
		return "", false, nil
	}
	values, err := s.readMap()
	if err != nil {
		return "", false, err
	}
	v, ok := values[name]
	if ok {
		if err := s.keychainSet(name, v); err != nil {
			return "", false, err
		}
		if err := s.fileChange(name, nil); err != nil {
			return "", false, err
		}
	}
	return v, ok, nil
}

func (s *Store) keychainSet(name, value string) error {
	if err := s.kr.Set(s.appID, name, value); err != nil {
		return fail("the system keychain refused %q (%s)", name, errName(err))
	}
	back, err := s.kr.Get(s.appID, name)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fail("the system keychain refused %q (%s)", name, errName(err))
	}
	if back != value {
		return fail("the system keychain did not keep %q", name)
	}
	known, err := s.indexNames()
	if err != nil {
		return err
	}
	for _, n := range known {
		if n == name {
			return nil
		}
	}
	if err := s.indexPut(append(known, name)); err != nil {
		return fail("the system keychain refused %q (%s)", name, errName(err))
	}
	return nil
}

// Set stores value under name. On an error nothing was written.
func (s *Store) Set(name, value string) error {
	if err := checkName(name); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setLocked(name, value)
}

func (s *Store) setLocked(name, value string) error {
	if s.modeLocked() == "keychain" {
		if err := s.keychainSet(name, value); err != nil {
			return err
		}
		if exists(s.file) {
			return s.fileChange(name, nil)
		}
		return nil
	}
	return s.fileChange(name, &value)
}

// Delete removes name; a name that is not stored is no error.
func (s *Store) Delete(name string) error {
	if err := checkName(name); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modeLocked() == "keychain" {
		if err := s.kr.Delete(s.appID, name); err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return fail("the system keychain refused to delete %q (%s)", name, errName(err))
		}
		known, err := s.indexNames()
		if err != nil {
			return err
		}
		kept := make([]string, 0, len(known))
		for _, n := range known {
			if n != name {
				kept = append(kept, n)
			}
		}
		if len(kept) != len(known) {
			if err := s.indexPut(kept); err != nil {
				return fail("the system keychain refused to delete %q (%s)", name, errName(err))
			}
		}
		if !exists(s.file) {
			return nil
		}
	}
	return s.fileChange(name, nil)
}

// Names lists the stored names, never values.
func (s *Store) Names() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.modeLocked() != "keychain" {
		values, err := s.readMap()
		if err != nil {
			return nil, err
		}
		out := make([]string, 0, len(values))
		for n := range values {
			out = append(out, n)
		}
		sort.Strings(out)
		return out, nil
	}
	found, err := s.indexNames()
	if err != nil {
		return nil, err
	}
	if exists(s.file) {
		values, err := s.readMap()
		if err != nil {
			return nil, err
		}
		for n := range values {
			found = append(found, n)
		}
	}
	return sortedSet(found), nil
}

// MigratePlain seals a legacy plain value and returns what is stored. The
// caller removes its plain copy only after this returns without an error. A
// value already sealed wins.
func (s *Store) MigratePlain(name, value string) (string, error) {
	if err := checkName(name); err != nil {
		return "", err
	}
	if value == "" {
		return "", nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, ok, err := s.getLocked(name)
	if err != nil {
		return "", err
	}
	if ok {
		return kept, nil
	}
	if err := s.setLocked(name, value); err != nil {
		return "", err
	}
	back, ok, err := s.getLocked(name)
	if err != nil {
		return "", err
	}
	if !ok || back != value {
		return "", fail("%q could not be sealed; keep the plain copy", name)
	}
	return value, nil
}
