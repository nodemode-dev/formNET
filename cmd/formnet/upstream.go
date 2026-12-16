package main

import (
	"log/slog"

	"github.com/nodemode-dev/formnet/internal/config"
	"github.com/nodemode-dev/formnet/internal/formsecrets"
	"github.com/nodemode-dev/formnet/internal/proxy"
	"github.com/nodemode-dev/formnet/internal/settings"
)

// upstreamKey is the key store name of the upstream proxy's password.
const upstreamKey = "upstream-proxy-password"

// upstreamPassword reads the password from the key store. A password an
// older FormNET kept in settings.json is sealed there first and only then
// removed from the file; if that fails the plain copy stays and is used.
func upstreamPassword(saved *settings.File, plain string, keys *formsecrets.Store, keyErr error, log *slog.Logger) (string, string) {
	if keys == nil {
		if plain != "" {
			return plain, ""
		}
		return "", "The upstream proxy's password could not be read: " + keyErr.Error()
	}
	if plain != "" {
		kept, err := keys.MigratePlain(upstreamKey, plain)
		if err != nil {
			log.Warn("the upstream proxy's password stays in settings.json until it can be sealed", "err", err)
			return plain, ""
		}
		if err := saved.DropUpstreamPassword(); err != nil {
			log.Warn("the plain upstream proxy password was sealed but not yet removed from settings.json", "err", err)
		}
		return kept, ""
	}
	value, _, err := keys.Get(upstreamKey)
	if err != nil {
		log.Warn("the upstream proxy's password could not be read", "err", err)
		return "", "The upstream proxy's password could not be read: " + err.Error()
	}
	return value, ""
}

// useUpstream gives the proxy the upstream proxy from the data folder, or
// from FORMNET_UPSTREAM_PROXY, which wins for this run and is never written.
// The password lives in the key store, never in settings.json. It returns a
// start notice when the password cannot be read.
func useUpstream(px *proxy.Proxy, cfg config.Config, saved *settings.File, keys *formsecrets.Store, keyErr error, log *slog.Logger) string {
	var kept proxy.UpstreamSetting
	note := ""
	if u := saved.Current().Upstream; u != nil {
		kept = proxy.UpstreamSetting{Enabled: u.Enabled, URL: u.URL, Bypass: u.Bypass, Username: u.Username}
		kept.Password, note = upstreamPassword(saved, u.Password, keys, keyErr, log)
		if note != "" && !u.Enabled {
			note = ""
		}
	}
	opts := proxy.UpstreamOptions{
		Saved: kept,
		Remember: func(s proxy.UpstreamSetting) error {
			if keys == nil {
				if s.Password != "" {
					return keyErr
				}
			} else if s.Password == "" {
				if err := keys.Delete(upstreamKey); err != nil {
					return err
				}
			} else if err := keys.Set(upstreamKey, s.Password); err != nil {
				return err
			}
			return saved.SetUpstream(settings.Upstream{Enabled: s.Enabled, URL: s.URL, Bypass: s.Bypass, Username: s.Username})
		},
	}
	if cfg.UpstreamSet {
		env, err := proxy.UpstreamFromURL(cfg.UpstreamProxy, kept.Bypass)
		if err != nil {
			log.Warn("FORMNET_UPSTREAM_PROXY not used; no upstream proxy in this run", "err", err)
			env = proxy.UpstreamSetting{Bypass: kept.Bypass}
		}
		opts.Env = &env
	}
	if err := px.UseUpstream(opts); err != nil {
		log.Warn("upstream proxy not used until the next change", "err", err)
		return note
	}
	if st := px.Upstream(); st.Active {
		log.Info("outgoing connections go through the upstream proxy", "upstream", st.URL, "bypass", len(st.Bypass), "from_env", st.FromEnv)
	}
	return note
}
