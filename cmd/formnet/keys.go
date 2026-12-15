package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/nodemode-dev/formnet/internal/app"
	"github.com/nodemode-dev/formnet/internal/config"
	"github.com/nodemode-dev/formnet/internal/formsecrets"
)

// openKeys opens the key store (internal/formsecrets). The Android app hands
// the data key it unwrapped with its Keystore key over as the first line of
// stdin (FORMNET_KEY_PIPE=1); without it the Android start stops here, and a
// new key is never made in its place.
func openKeys(cfg config.Config, stdin *bufio.Reader) (*formsecrets.Store, error) {
	if !cfg.KeyPipe {
		return formsecrets.New(app.Product, cfg.Data, nil, "")
	}
	if !cfg.Desktop {
		return nil, errors.New("FORMNET_KEY_PIPE is only for the app that starts formnet")
	}
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return nil, errors.New("the app gave no key on standard input")
	}
	key, err := hex.DecodeString(strings.TrimSpace(line))
	if err != nil || len(key) != 32 {
		return nil, errors.New("the key on standard input is not a 32-byte key")
	}
	defer clear(key)
	return formsecrets.New(app.Product, cfg.Data, key, "")
}
