package agentlookup_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/nodemode-dev/formnet/internal/agentlookup"
)

// The 1.2.0 Windows starter, run on any system: every case passes platform
// "windows" and a made-up environment, and the shims are plain files in a
// temporary folder, so nothing is started.

var winCmd = []string{`COMSPEC=C:\Windows\cmd.exe`}

const typed = `Remove the "red car & del /q *.png`

const npmCodexShim = "@ECHO off\r\nGOTO start\r\n:find_dp0\r\nSET dp0=%~dp0\r\nEXIT /b\r\n:start\r\nSETLOCAL\r\nCALL :find_dp0\r\n\r\n" +
	"IF EXIST \"%dp0%\\node.exe\" (\r\n  SET \"_prog=%dp0%\\node.exe\"\r\n) ELSE (\r\n  SET \"_prog=node\"\r\n" +
	"  SET PATHEXT=%PATHEXT:;.JS;=;%\r\n)\r\n\r\nendLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & \"%_prog%\"  " +
	"\"%dp0%\\node_modules\\@openai\\codex\\bin\\codex.js\" %*\r\n"

const pnpmShim = "@SETLOCAL\r\n@IF NOT DEFINED NODE_PATH (\r\n  @SET \"NODE_PATH=C:\\pnpm\\global\\5\\node_modules\"\r\n) ELSE (\r\n" +
	"  @SET \"NODE_PATH=%NODE_PATH%;C:\\pnpm\\global\\5\\node_modules\"\r\n)\r\n@IF EXIST \"%~dp0\\node.exe\" (\r\n" +
	"  \"%~dp0\\node.exe\"  \"%~dp0\\global\\5\\node_modules\\@anthropic-ai\\claude-code\\cli.js\" %*\r\n) ELSE (\r\n" +
	"  @SET PATHEXT=%PATHEXT:;.JS;=;%\r\n  node  \"%~dp0\\global\\5\\node_modules\\@anthropic-ai\\claude-code\\cli.js\" %*\r\n)\r\n"

const bunShim = "@\"%~dp0\\bun.exe\" \"%~dp0\\install\\global\\node_modules\\tool\\cli.js\" %*\r\n"

func TestAnNpmShimInAnyLetterCaseOrWithTrailingDotsStartsNodeAndItsScript(t *testing.T) {
	for _, name := range []string{"codex.cmd", "codex.CMD", "codex.Cmd", "codex.cmd.", "codex.cmd ", "codex.cmd. .", "codex.bat"} {
		dir := t.TempDir()
		shim := put(t, filepath.Join(dir, name), npmCodexShim)
		script := put(t, filepath.Join(dir, "node_modules", "@openai", "codex", "bin", "codex.js"), "")
		node := put(t, filepath.Join(dir, "node.exe"), "")
		got, err := agentlookup.StartArgv([]string{shim, "--", typed}, winCmd, "windows")
		if want := []string{node, script, "--", typed}; err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: argv = %q, %v", name, got, err)
		}
	}
}

func TestAPnpmShimThatSetsNodePathStartsNodeAndItsScript(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "claude.CMD"), pnpmShim)
	script := put(t, filepath.Join(dir, "global", "5", "node_modules", "@anthropic-ai", "claude-code", "cli.js"), "")
	elsewhere := put(t, filepath.Join(t.TempDir(), "node.exe"), "")
	got, err := agentlookup.StartArgv([]string{shim, typed}, []string{"PATH=" + filepath.Dir(elsewhere)}, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{elsewhere, script, typed}) {
		t.Fatalf("argv with node on PATH = %q, %v", got, err)
	}
	node := put(t, filepath.Join(dir, "node.exe"), "")
	got, err = agentlookup.StartArgv([]string{shim, typed}, []string{"PATH=" + filepath.Dir(elsewhere)}, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{node, script, typed}) {
		t.Fatalf("argv with node beside the shim = %q, %v", got, err)
	}
}

func TestABunShimStartsBunAndItsScript(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "tool.cmd"), bunShim)
	script := put(t, filepath.Join(dir, "install", "global", "node_modules", "tool", "cli.js"), "")
	bun := put(t, filepath.Join(dir, "bun.exe"), "")
	got, err := agentlookup.StartArgv([]string{shim, "a b"}, winCmd, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{bun, script, "a b"}) {
		t.Fatalf("argv = %q, %v", got, err)
	}
	put(t, shim, "@bun \"%~dp0\\install\\global\\node_modules\\tool\\cli.js\" %*\r\n")
	if err := os.Remove(bun); err != nil {
		t.Fatal(err)
	}
	onPath := put(t, filepath.Join(t.TempDir(), "bun.exe"), "")
	got, err = agentlookup.StartArgv([]string{shim, typed}, []string{"PATH=" + filepath.Dir(onPath)}, "windows")
	if err != nil || !reflect.DeepEqual(got, []string{onPath, script, typed}) {
		t.Fatalf("bare bun argv = %q, %v", got, err)
	}
}

func TestAShimWhoseLinesNameDifferentRunnersIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "tool.cmd"), "\"%~dp0\\node.exe\" \"%~dp0\\cli.js\" %*\r\nbun \"%~dp0\\cli.js\" %*\r\n")
	put(t, filepath.Join(dir, "cli.js"), "")
	put(t, filepath.Join(dir, "node.exe"), "")
	if got := agentlookup.ShimTarget(shim, []string{}); got != nil {
		t.Fatalf("two runners followed: %q", got)
	}
	put(t, shim, "SET \"_prog=%dp0%\\python.exe\"\r\n\"%_prog%\" \"%dp0%\\cli.js\" %*\r\n")
	if got := agentlookup.ShimTarget(shim, []string{}); got != nil {
		t.Fatalf("unknown _prog followed: %q", got)
	}
}

func TestAShimWithAMissingTargetOrRunnerFallsBackToTheCheckedInterpreter(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "codex.cmd"), npmCodexShim)
	if got := agentlookup.ShimTarget(shim, []string{}); got != nil {
		t.Fatalf("missing script followed: %q", got)
	}
	put(t, filepath.Join(dir, "node_modules", "@openai", "codex", "bin", "codex.js"), "")
	if got := agentlookup.ShimTarget(shim, []string{}); got != nil {
		t.Fatalf("missing runner followed: %q", got)
	}
	got, err := agentlookup.StartArgv([]string{shim, "--version"}, winCmd, "windows")
	if want := []string{`C:\Windows\cmd.exe`, "/c", shim, "--version"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, %v", got, err)
	}
	var refused *agentlookup.CommandLineRefused
	if _, err := agentlookup.StartArgv([]string{shim, typed}, winCmd, "windows"); !errors.As(err, &refused) {
		t.Fatalf("typed text through cmd.exe: err = %v", err)
	}
}

func TestALauncherThatSetsItsOwnVariablesIsNotReadAsAShim(t *testing.T) {
	dir := t.TempDir()
	shim := put(t, filepath.Join(dir, "bin", "agy.cmd"), "@echo off\r\nset ELECTRON_RUN_AS_NODE=1\r\n\"%~dp0..\\App.exe\" %*\r\n")
	put(t, filepath.Join(dir, "App.exe"), "")
	if got := agentlookup.ShimTarget(shim, []string{}); got != nil {
		t.Fatalf("launcher followed: %q", got)
	}
}

func TestTheProgramPathIsHeldToTheSameCharacterRule(t *testing.T) {
	for _, c := range []string{"&", "|", "<", ">", "^", "(", ")", "!", "%", `"`, "\x01"} {
		_, err := agentlookup.StartArgv([]string{`C:\to` + c + `ol\tool.cmd`, "--version"}, winCmd, "windows")
		if err == nil || !strings.Contains(err.Error(), "path of this program") {
			t.Fatalf("%q: err = %v", c, err)
		}
	}
}

func TestAQuotedProgramPathMayNotBeFollowedByAQuotedWordOrHoldAnAtSign(t *testing.T) {
	spaced := `C:\Users\A B\npm\tool.cmd`
	got, err := agentlookup.StartArgv([]string{spaced, "--version"}, winCmd, "windows")
	if want := []string{`C:\Windows\cmd.exe`, "/c", spaced, "--version"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, %v", got, err)
	}
	for _, words := range [][]string{{spaced, "two words"}, {spaced, ""}, {`C:\Users\a@b c\tool.cmd`}} {
		got, err := agentlookup.StartArgv(words, winCmd, "windows")
		short := agentlookup.ShortName(words[0])
		if short == words[0] {
			if !errors.Is(err, agentlookup.ErrUnsafeArg) {
				t.Fatalf("%q: err = %v", words, err)
			}
			continue
		}
		if want := append([]string{`C:\Windows\cmd.exe`, "/c", short}, words[1:]...); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: argv = %q, %v", words, got, err)
		}
	}
	if _, err := agentlookup.StartArgv([]string{spaced, "tab\there"}, winCmd, "windows"); !errors.Is(err, agentlookup.ErrUnsafeArg) {
		t.Fatalf("a tab in a word: err = %v", err)
	}
	got, err = agentlookup.StartArgv([]string{`C:\npm\tool.cmd`, "two words", ""}, winCmd, "windows")
	if err != nil || !reflect.DeepEqual(got[len(got)-2:], []string{"two words", ""}) {
		t.Fatalf("argv = %q, %v", got, err)
	}
}

func TestPlainWordsStillGoThroughTheInterpreter(t *testing.T) {
	for _, word := range []string{"plain", "two words", "--flag=value", `C:\Users\A B\file.txt`, "a,b;c", "it's fine", "user@host"} {
		got, err := agentlookup.StartArgv([]string{`C:\npm\tool.cmd`, word}, winCmd, "windows")
		if want := []string{`C:\Windows\cmd.exe`, "/c", `C:\npm\tool.cmd`, word}; err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: argv = %q, %v", word, got, err)
		}
	}
}

func TestAProgramThatIsNotABatchFileStartsDirectlyWithAnyWords(t *testing.T) {
	for _, program := range []string{`C:\bin\claude.exe`, `C:\bin\claude`, `C:\bin\claude.cmdx`} {
		got, err := agentlookup.StartArgv([]string{program, typed}, winCmd, "windows")
		if err != nil || !reflect.DeepEqual(got, []string{program, typed}) {
			t.Fatalf("%s: argv = %q, %v", program, got, err)
		}
	}
}

func TestBatchFileReadsTheNameAsWindowsOpensIt(t *testing.T) {
	cases := map[string]bool{"a.cmd": true, "a.BAT": true, "a.cmd. ": true, "a.cmd::$DATA": true, "a.exe": false, "a.cmd.exe": false, "cmd": false}
	for name, want := range cases {
		if got := agentlookup.BatchFile(`C:\x\` + name); got != want {
			t.Fatalf("%q: batch = %v", name, got)
		}
	}
}

func TestARefusalMakesACheckReportBroken(t *testing.T) {
	agentlookup.Forget()
	t.Cleanup(agentlookup.Forget)
	found := agentlookup.Check(agentlookup.Found{Program: "codex", Title: "Codex", Path: `C:\a&b\codex.cmd`, State: "found"}, winCmd, 0, true, "windows")
	if found.State != "broken" || !strings.Contains(found.Error, "standard input or a file") {
		t.Fatalf("state = %q, error = %q", found.State, found.Error)
	}
}

func TestTheStarterFollowsTheSharedFinderVersion(t *testing.T) {
	if agentlookup.Version != "1.2.0" || agentlookup.SpecSHA256 != "83cce4f6826747d70ade7f0340e69602187ca27b8e386e0f913ac06b5bfd911b" {
		t.Fatalf("version %s, hash %s", agentlookup.Version, agentlookup.SpecSHA256)
	}
}

func put(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
