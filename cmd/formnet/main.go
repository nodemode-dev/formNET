// Command formnet records what programs on this computer actually send and
// receive: an intercepting proxy for the HTTP(S) a program is pointed through
// it, and a machine view of every connection the computer holds.
package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	formnet "github.com/nodemode-dev/formnet"
	"github.com/nodemode-dev/formnet/internal/app"
	"github.com/nodemode-dev/formnet/internal/ca"
	"github.com/nodemode-dev/formnet/internal/config"
	"github.com/nodemode-dev/formnet/internal/flow"
	"github.com/nodemode-dev/formnet/internal/machine"
	"github.com/nodemode-dev/formnet/internal/providers"
	"github.com/nodemode-dev/formnet/internal/proxy"
	"github.com/nodemode-dev/formnet/internal/server"
	"github.com/nodemode-dev/formnet/internal/settings"
	"github.com/nodemode-dev/formnet/internal/sysproxy"
	"github.com/nodemode-dev/formnet/internal/terminal"
	"github.com/nodemode-dev/formnet/internal/userfile"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	if cmd == "run" && len(args) > 1 && args[1] == "mcp" {
		cmd, args = "mcp", args[1:]
	}
	switch cmd {
	case "serve":
		return serve(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, app.Version)
		return 0
	case "ca":
		return caCommand(args[1:], stdout, stderr)
	case "snapshot":
		return snapshot(stdout, stderr)
	case "sysproxy":
		return sysproxy.Command(args[1:], stdout, stderr)
	case "url":
		return printURL(stdout, stderr)
	case "open":
		return openBrowser(stdout, stderr)
	case "mcp", "--mcp":
		return mcpCommand(args[1:], os.Stdin, stdout, stderr)
	case "agents":
		return agentsCommand(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "formnet: unknown command %q\n\n", cmd)
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `usage: formnet [command]

  serve            start the proxy, the machine view and the web client (the default)
  url              print the address of the running formnet, with this run's session token
  open             open that address in the browser
  ca               print the root certificate's path, fingerprint and trust state
  ca --json        the same as one JSON object (path, fingerprint, trusted, not_after, ...)
  ca export PATH   write the root certificate (PEM) to PATH
  ca trust         print the command that makes this computer trust the root
  snapshot         print the machine's connection table once, as JSON
  sysproxy         print whether the system proxy points at formnet (macOS, Windows)
  sysproxy on|off  ask the running formnet to set the system proxy, or put the previous one back
  sysproxy restore put back the system proxy a formnet that did not stop cleanly left (no server needed)
  run mcp          serve MCP on stdio for agents; reads the running formnet, starts nothing (mcp and --mcp do the same)
  run mcp --check  print the app, its version and the number of tools as one line of JSON, then stop
  agents sync      write agents/, the skill pack's tool table and .agents/skills (in the repository)
  agents check     fail when those files are stale or a skill breaks the format contract
  version          print the version
  help             this text

Settings (environment):
  FORMNET_DATA              data folder (CA, exports); default ~/formnet
  FORMNET_ADDR              web client and API; default 127.0.0.1:8760 (loopback only)
  FORMNET_PROXY_ADDR        proxy; default 127.0.0.1:8761 (loopback only)
  FORMNET_BODY_LIMIT        bytes of each body kept; default 262144
  FORMNET_FLOW_LIMIT        flows kept in memory; default 5000
  FORMNET_PASSTHROUGH       hosts tunnelled without interception, comma-separated
  FORMNET_INTERCEPT         auto (open HTTPS while the root is trusted), on, or off; default auto
  FORMNET_MACHINE_INTERVAL  seconds between machine snapshots; default 2
  FORMNET_REVERSE_DNS       1 to name remote addresses in the machine view (sends PTR queries); default off
  FORMNET_TOKEN             this run's session token; default a new one, kept in <data>/token
  FORMNET_SYSTEM_PROXY      1 to point the system proxy at formnet while it runs, 0 not to (macOS, Windows); default off
  FORMNET_REMOTE_CAPTURE    1 to let other devices use the proxy on this computer's network addresses, 0 not to; default off
  FORMNET_REMOTE_ALLOW      addresses or CIDR ranges allowed to, comma-separated; at least one is needed to turn it on
  FORMNET_UPSTREAM_PROXY    http://, https:// or socks5://[user:password@]host:port that formnet's own connections go through, or off; for this run only

Interception, the passthrough list and the system proxy chosen in the web
client are kept in <data>/settings.json; FORMNET_INTERCEPT,
FORMNET_PASSTHROUGH or FORMNET_SYSTEM_PROXY, when set, wins for that run and
is not written there. While the system proxy points at formnet, the settings
it replaced are kept in <data>/sysproxy.json and put back when formnet stops,
or at the next start after a crash.

The web client answers only to a page opened with the session token: use the
address "formnet serve" prints, or run "formnet open". Scripts send the token
as "Authorization: Bearer <token>" to read; changes need the FormNET window.
"formnet mcp" uses its own key, <data>/agent-token, and FormNET asks in its
window before any change an agent makes.

Point a program at the proxy, for example:
  curl -x http://127.0.0.1:8761 --cacert ~/formnet/ca.pem https://example.com/
  HTTPS_PROXY=http://127.0.0.1:8761 HTTP_PROXY=http://127.0.0.1:8761 some-program
`)
}

func logger(stderr io.Writer) *slog.Logger {
	return slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func serve(stdout, stderr io.Writer) int {
	log := logger(stderr)
	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		return 2
	}
	if err := os.MkdirAll(cfg.Data, 0o700); err != nil {
		log.Error("data folder", "path", cfg.Data, "err", err)
		return 1
	}
	msg, recoverErr := sysproxy.Recover(cfg.Data)
	if recoverErr != nil {
		log.Warn("system proxy left by the last run", "err", recoverErr, "run", "formnet sysproxy restore")
	} else if msg != "" {
		log.Info(msg)
	}
	authority, err := ca.Load(cfg.Data)
	if err != nil {
		log.Error("certificate authority", "err", err)
		return 1
	}

	stdin := bufio.NewReader(os.Stdin)
	keys, keyErr := openKeys(cfg, stdin)
	if keyErr != nil {
		if cfg.KeyPipe {
			log.Error("key store", "err", keyErr)
			return 1
		}
		log.Warn("key store not opened; provider keys and the upstream proxy password cannot be used in this run", "err", keyErr)
	}

	stopOn := []os.Signal{os.Interrupt, syscall.SIGTERM}
	// Asking for an ignored SIGHUP would un-ignore it and break nohup.
	if !signal.Ignored(syscall.SIGHUP) {
		stopOn = append(stopOn, syscall.SIGHUP)
	}
	ctx, stop := signal.NotifyContext(context.Background(), stopOn...)
	defer stop()
	if cfg.Desktop {
		signal.Ignore(syscall.SIGPIPE)
		go func() {
			_, _ = io.Copy(io.Discard, stdin)
			stop()
			log.Info("the desktop app closed its pipe; stopping")
		}()
	}

	prev := readPrevious(cfg.Data)
	bound, err := claim(cfg, prev, stderr)
	if err != nil {
		log.Error("listen", "err", err)
		return 1
	}
	if recoverErr != nil {
		bound.notices = append(bound.notices, recoverErr.Error())
	}
	apiAddr, proxyAddr := bound.api.Addr().String(), bound.proxy.Addr().String()
	token, err := sessionToken(cfg)
	if err != nil {
		_ = bound.api.Close()
		_ = bound.proxy.Close()
		log.Error("session token", "err", err)
		return 1
	}
	agents, err := agentKey(cfg)
	if err != nil {
		_ = bound.api.Close()
		_ = bound.proxy.Close()
		log.Error("agent key", "err", err)
		return 1
	}
	windowKey, claimCode := "", ""
	if cfg.Desktop {
		windowKey = server.NewKey()
	} else {
		claimCode = server.NewKey()
	}
	info := authority.Info()
	saved, err := settings.Open(cfg.Data)
	if err != nil {
		log.Warn("settings file not read; using the defaults until the next change", "err", err)
	}
	kept := saved.Current()
	mode, passthrough := kept.Intercept, kept.Passthrough
	if cfg.InterceptSet {
		mode = cfg.Intercept
	}
	if cfg.PassthroughSet {
		passthrough = cfg.Passthrough
	}
	intercept := mode == "on" || (mode == "auto" && info.Trusted)

	store := flow.NewStore(cfg.FlowLimit)
	monitor := machine.NewMonitorWithOptions(machine.Options{Interval: cfg.MachineInterval, Log: log, ReverseDNS: cfg.ReverseDNS})
	go monitor.Run(ctx)

	px := proxy.New(proxy.Options{
		CA:            authority,
		Store:         store,
		BodyLimit:     cfg.BodyLimit,
		Passthrough:   passthrough,
		InterceptMode: mode,
		Trusted:       authority.TrustedNow,
		Owner:         clientOwner(monitor, store),
		Refuse:        []string{apiAddr, proxyAddr},
		Log:           log,
	})
	startRemote := useTraffic(px, cfg, saved, log)
	if note := useUpstream(px, cfg, saved, keys, keyErr, log); note != "" {
		bound.notices = append(bound.notices, note)
	}
	proxyErr := make(chan error, 1)
	go func() { proxyErr <- px.Serve(ctx, bound.proxy) }()

	remember := func(u server.ProxySettings) error { return saved.Update(u.Intercept, u.Passthrough) }
	systemProxy := sysproxy.New(sysproxy.Options{Data: cfg.Data, Address: proxyAddr, API: apiAddr, Enabled: kept.SystemProxy, Remember: saved.SetSystemProxy, Log: log})
	terminals := terminal.New(terminal.Options{APIAddr: apiAddr, ProxyAddr: proxyAddr, CAPath: info.Path, Log: log})
	defer terminals.Close()
	api := &http.Server{
		Handler:           server.Handler(server.Deps{Addr: apiAddr, Token: token, WindowKey: windowKey, ClaimCode: claimCode, AgentKey: agents, Store: store, Proxy: px, CA: authority, Machine: monitor, Dist: formnet.Dist(), ThirdParty: formnet.ThirdPartyNotices(), Log: log, Notices: bound.notices, Quit: stop, Remember: remember, SystemProxy: systemProxy, BodyLimit: cfg.BodyLimit, Terminals: terminals, Providers: providers.New(saved, keys, keyErr), Traffic: px, Protocol: px, Data: cfg.Data}),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	apiErr := make(chan error, 1)
	go func() { apiErr <- api.Serve(bound.api) }()

	if err := waitForProxy(px, proxyErr); err != nil {
		log.Error("proxy", "addr", proxyAddr, "err", err)
		return 1
	}
	startRemote()
	if err := writeEndpoints(cfg.Data, endpoints{Product: app.Product, Version: app.Version, PID: os.Getpid(), Addr: apiAddr, ProxyAddr: proxyAddr, CAPath: info.Path, Started: time.Now().UTC()}); err != nil {
		log.Warn("endpoints file", "err", err)
	}
	defer removeEndpoints(cfg.Data)
	log.Info("formnet", "version", app.Version, "open", windowURL(apiAddr, token, claimCode), "proxy", proxyAddr, "data", cfg.Data, "ca_trusted", info.Trusted, "intercept", intercept, "intercept_mode", mode)
	switch {
	case !info.Trusted && !intercept:
		log.Info("the root certificate is not trusted yet, so HTTPS is counted but not opened", "run", "formnet ca trust")
	case !info.Trusted && intercept:
		log.Info("HTTPS is opened although the root is not trusted; programs that verify certificates will refuse the proxy", "run", "formnet ca trust")
	}
	if info.Notice != "" {
		log.Warn(info.Notice)
	}
	if windowKey != "" {
		// The desktop app keeps this for its window; stdout is its private pipe.
		fmt.Fprintf(stdout, "%s%s\n", windowKeyLine, windowKey)
	}
	// The desktop app waits for this line before it opens its window.
	fmt.Fprintf(stdout, "formnet desktop ready http://%s/\n", apiAddr)

	wantSystemProxy := kept.SystemProxy
	if cfg.SystemProxySet {
		wantSystemProxy = cfg.SystemProxy
	}
	if ok, _ := sysproxy.Supported(); ok && wantSystemProxy && ctx.Err() == nil {
		if err := systemProxy.Enable(); err != nil {
			log.Warn("system proxy not set", "err", err)
		}
	}

	code := 0
	select {
	case <-ctx.Done():
	case err := <-proxyErr:
		if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, http.ErrServerClosed) {
			log.Error("proxy stopped", "err", err)
			code = 1
		}
	case err := <-apiErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("api stopped", "err", err)
			code = 1
		}
	}
	if err := systemProxy.Close(); err != nil {
		log.Warn("system proxy not put back", "err", err, "run", "formnet sysproxy restore")
	}
	terminals.Close()
	removeEndpoints(cfg.Data)
	stop()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = api.Shutdown(shutdown)
	return code
}

// waitForProxy returns once the proxy is listening, or with its error.
func waitForProxy(px *proxy.Proxy, errs <-chan error) error {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-errs:
			if err == nil {
				err = errors.New("stopped before it was ready")
			}
			return err
		default:
		}
		if px.Status().Running {
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
	return errors.New("not listening after 5 seconds")
}

const tokenFile = "token"

// sessionToken uses the configured token or makes one for this run, keeping
// it in the data folder (owner-readable only) for `formnet url` and `open`.
func sessionToken(cfg config.Config) (string, error) {
	token := cfg.Token
	if token == "" {
		var b [24]byte
		if _, err := rand.Read(b[:]); err != nil {
			return "", err
		}
		token = hex.EncodeToString(b[:])
	}
	path := filepath.Join(cfg.Data, tokenFile)
	if err := userfile.Write(path, []byte(token+"\n")); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return token, nil
}

// agentKey makes the outside agents' key for this run and keeps it in
// <data>/agent-token (owner-readable only) for `formnet mcp`. It is never
// the session token: it reaches only the routes formnet mcp uses, and each
// change made with it waits for the person in the window.
func agentKey(cfg config.Config) (string, error) {
	key := server.NewKey()
	path := filepath.Join(cfg.Data, server.AgentTokenFile)
	if err := userfile.Write(path, []byte(key+"\n")); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return key, nil
}

// windowKeyLine is the stdout line that hands the desktop app the window
// key; the key is never written to disk or to the log.
const windowKeyLine = "formnet window key "

// windowURL is the address `formnet serve` logs: the session URL and, in the
// fragment, the code that lets the page opened from it become the window.
func windowURL(addr, token, claimCode string) string {
	if claimCode == "" {
		return sessionURL(addr, token)
	}
	return sessionURL(addr, token) + "#claim=" + claimCode
}

func sessionURL(addr, token string) string {
	return "http://" + addr + "/?token=" + token
}

// currentURL reads the token the running formnet wrote.
func currentURL(stderr io.Writer) (string, bool) {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(stderr, "formnet:", err)
		return "", false
	}
	raw, err := os.ReadFile(filepath.Join(cfg.Data, tokenFile))
	if err != nil {
		fmt.Fprintln(stderr, "formnet: no session token found; is formnet serve running with this data folder?")
		return "", false
	}
	addr := cfg.Addr
	if e, ok := readEndpoints(cfg.Data); ok && e.Addr != "" {
		addr = e.Addr
	}
	return sessionURL(addr, strings.TrimSpace(string(raw))), true
}

func printURL(stdout, stderr io.Writer) int {
	url, ok := currentURL(stderr)
	if !ok {
		return 1
	}
	fmt.Fprintln(stdout, url)
	return 0
}

func openBrowser(stdout, stderr io.Writer) int {
	url, ok := currentURL(stderr)
	if !ok {
		return 1
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "formnet: could not open a browser (%v); open this yourself:\n%s\n", err, url)
		return 1
	}
	fmt.Fprintln(stdout, url)
	return 0
}

func caCommand(args []string, stdout, stderr io.Writer) int {
	log := logger(stderr)
	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		return 2
	}
	if err := os.MkdirAll(cfg.Data, 0o700); err != nil {
		log.Error("data folder", "path", cfg.Data, "err", err)
		return 1
	}
	authority, err := ca.Load(cfg.Data)
	if err != nil {
		log.Error("certificate authority", "err", err)
		return 1
	}
	info := authority.Info()
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "":
		fmt.Fprintf(stdout, "path:        %s\nfingerprint: %s\nexpires:     %s\ntrusted:     %t\n", info.Path, info.Fingerprint, info.NotAfter.Format(time.RFC3339), info.Trusted)
		if !info.Trusted {
			fmt.Fprintf(stdout, "\n%s\n  %s\n", info.TrustHint, info.TrustCommand)
		}
		return 0
	case "--json", "json":
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(info); err != nil {
			log.Error("json", "err", err)
			return 1
		}
		return 0
	case "export":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "formnet ca export needs a path")
			return 2
		}
		target := filepath.Clean(args[1])
		if err := os.WriteFile(target, authority.PEM(), 0o644); err != nil {
			log.Error("write", "path", target, "err", err)
			return 1
		}
		fmt.Fprintf(stdout, "wrote %s\n", target)
		return 0
	case "trust":
		fmt.Fprintf(stdout, "%s\n\n  %s\n", info.TrustHint, info.TrustCommand)
		if info.Trusted {
			fmt.Fprintln(stdout, "\nThis computer already trusts the root.")
		}
		return 0
	default:
		fmt.Fprintf(stderr, "formnet ca: unknown subcommand %q\n", sub)
		return 2
	}
}

func snapshot(stdout, stderr io.Writer) int {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	snap, err := machine.Take(ctx)
	if err != nil && !snap.Supported {
		fmt.Fprintln(stderr, "formnet snapshot:", err)
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(snap)
	return 0
}
