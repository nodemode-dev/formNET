package agentlookup

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const npmShim = "@ECHO off\r\nGOTO start\r\n:find_dp0\r\nSET dp0=%~dp0\r\nEXIT /b\r\n:start\r\nSETLOCAL\r\nCALL :find_dp0\r\n\r\nIF EXIST \"%dp0%\\node.exe\" (\r\n  SET \"_prog=%dp0%\\node.exe\"\r\n) ELSE (\r\n  SET \"_prog=node\"\r\n  SET PATHEXT=%PATHEXT:;.JS;=;%\r\n)\r\n\r\nendLocal & goto #_undefined_# 2>NUL || title %COMSPEC% & \"%_prog%\"  \"%dp0%\\node_modules\\@anthropic-ai\\claude-code\\cli.js\" %*\r\n"

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestStartArgvRunsAnNpmShimTargetWithoutCmd(t *testing.T) {
	dir := t.TempDir()
	shim := filepath.Join(dir, "claude.cmd")
	writeFile(t, shim, npmShim)
	cli := filepath.Join(dir, "node_modules", "@anthropic-ai", "claude-code", "cli.js")
	writeFile(t, cli, "")
	node := filepath.Join(dir, "node.exe")
	writeFile(t, node, "")
	prompt := `explain the "Accept header & fix it 50% done`
	got, err := StartArgv([]string{shim, prompt}, []string{"COMSPEC=cmd.exe"}, "windows")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{node, cli, prompt}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

func TestStartArgvFindsNodeOnThePathForAnNpmShim(t *testing.T) {
	dir := t.TempDir()
	shim := filepath.Join(dir, "npm", "claude.cmd")
	writeFile(t, shim, npmShim)
	cli := filepath.Join(dir, "npm", "node_modules", "@anthropic-ai", "claude-code", "cli.js")
	writeFile(t, cli, "")
	node := filepath.Join(dir, "nodejs", "node.exe")
	writeFile(t, node, "")
	env := []string{"PATH=" + filepath.Join(dir, "empty") + string(os.PathListSeparator) + filepath.Dir(node)}
	got, err := StartArgv([]string{shim, "hi"}, env, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{node, cli, "hi"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

func TestStartArgvCmdFallbackRefusesWordsCmdWouldRead(t *testing.T) {
	dir := t.TempDir()
	shim := filepath.Join(dir, "claude.cmd")
	writeFile(t, shim, "@echo off\r\nsomething.exe %*\r\n")
	refused := []string{
		`explain the "Accept header & fix it`,
		"50% done",
		"a&b",
		"a|b",
		"a>b",
		"a^b",
		"line one\nline two",
		"tab\x7f",
		`"quoted"`,
		"fix this & that",
		"a (b) <c>",
		"wow!",
	}
	for _, w := range refused {
		if _, err := StartArgv([]string{shim, w}, nil, "windows"); err == nil {
			t.Errorf("%q was accepted", w)
		}
	}
	accepted := []string{"hello", "fix this and that", "--resume", "abc-123", "a,b;c", "user@host"}
	for _, w := range accepted {
		got, err := StartArgv([]string{shim, w}, []string{"COMSPEC=cmd.exe"}, "windows")
		if err != nil {
			t.Errorf("%q was refused: %v", w, err)
			continue
		}
		if want := []string{"cmd.exe", "/c", shim, w}; !reflect.DeepEqual(got, want) {
			t.Errorf("argv = %q, want %q", got, want)
		}
	}
}

func TestStartArgvCmdFallbackRefusesSpecialsWhenTheProgramPathIsQuoted(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "with space")
	shim := filepath.Join(dir, "claude.cmd")
	writeFile(t, shim, "@echo off\r\nsomething.exe %*\r\n")
	if _, err := StartArgv([]string{shim, "fix this & that"}, nil, "windows"); err == nil {
		t.Fatal("a special character was accepted after a quoted program path")
	}
	if _, err := StartArgv([]string{shim, "tab\there"}, nil, "windows"); err == nil {
		t.Error("a tab was accepted after a quoted program path")
	}
	short := ShortName(shim)
	for _, w := range []string{"fix this and that", ""} {
		got, err := StartArgv([]string{shim, w}, nil, "windows")
		if short == shim {
			if err == nil {
				t.Errorf("%q was accepted after a quoted program path", w)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got[len(got)-2:], []string{short, w}) {
			t.Errorf("%q: argv = %q, %v, want the short name %q", w, got, err, short)
		}
	}
	got, err := StartArgv([]string{shim, "--resume", "abc-123"}, []string{"COMSPEC=cmd.exe"}, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"cmd.exe", "/c", shim, "--resume", "abc-123"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
	at := filepath.Join(t.TempDir(), "with space", "a@b", "claude.cmd")
	writeFile(t, at, "@echo off\r\nsomething.exe %*\r\n")
	got, err = StartArgv([]string{at, "hello"}, nil, "windows")
	if atShort := ShortName(at); atShort == at {
		if err == nil {
			t.Fatal("an @ in a program path with a space was accepted")
		}
	} else if err != nil || !reflect.DeepEqual(got[len(got)-2:], []string{atShort, "hello"}) {
		t.Fatalf("argv = %q, %v, want the short name %q", got, err, atShort)
	}
}

func TestStartArgvRunsAnExeAsGiven(t *testing.T) {
	got, err := StartArgv([]string{`C:\bin\claude.exe`, `a "b" & c`}, nil, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{`C:\bin\claude.exe`, `a "b" & c`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q", got)
	}
}

func TestStartArgvQuotesForTheLoginShell(t *testing.T) {
	got, err := StartArgv([]string{"/bin/claude", "a b"}, []string{"SHELL=/bin/sh"}, "darwin")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || !strings.HasSuffix(got[3], "'a b'") {
		t.Fatalf("argv = %q", got)
	}
}
