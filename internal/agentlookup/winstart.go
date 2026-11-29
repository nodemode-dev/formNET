package agentlookup

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var shimTarget = regexp.MustCompile(`"%dp0%\\([^"%]+)"\s+%\*`)

// windowsArgv starts a .cmd or .bat program on Windows. An npm shim is
// resolved to the node or exe it runs, so the arguments reach the program
// as written; any other batch file goes through cmd.exe with only the
// arguments cmd passes on unchanged.
func windowsArgv(cmd []string, env []string) ([]string, error) {
	if target := shimArgv(cmd[0], env); target != nil {
		return append(target, cmd[1:]...), nil
	}
	if err := cmdSafe(cmd); err != nil {
		return nil, err
	}
	return append([]string{or(get(env, "COMSPEC"), "cmd.exe"), "/c"}, cmd...), nil
}

func shimArgv(shim string, env []string) []string {
	body, err := os.ReadFile(shim)
	if err != nil || len(body) > 64<<10 {
		return nil
	}
	m := shimTarget.FindAllSubmatch(body, -1)
	if len(m) == 0 {
		return nil
	}
	rel := filepath.FromSlash(strings.ReplaceAll(string(m[len(m)-1][1]), `\`, "/"))
	dir := filepath.Dir(shim)
	target := filepath.Join(dir, rel)
	if !isFile(target) {
		return nil
	}
	switch strings.ToLower(filepath.Ext(target)) {
	case ".exe":
		return []string{target}
	case ".js", ".cjs", ".mjs":
		if node := filepath.Join(dir, "node.exe"); isFile(node) {
			return []string{node, target}
		}
		for _, d := range filepath.SplitList(get(env, "PATH")) {
			if node := filepath.Join(d, "node.exe"); d != "" && isFile(node) {
				return []string{node, target}
			}
		}
	}
	return nil
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

// cmdSafe accepts only words cmd.exe /c passes to the batch file as
// written: no control characters, percent signs or double quotes, and cmd's
// special characters only inside a word that will be quoted (one holding a
// space or tab), and only while the program path itself is not quoted. A
// quoted program path keeps its quotes only when it is the one quoted word,
// so then no other word may be quoted or empty.
func cmdSafe(cmd []string) error {
	quotedProgram := strings.ContainsAny(cmd[0], " \t")
	if quotedProgram && strings.Contains(cmd[0], "@") {
		return fmt.Errorf("argument 0 holds an @ in a path with a space, which cmd cannot run intact")
	}
	for i, w := range cmd {
		if i > 0 && quotedProgram && (w == "" || strings.ContainsAny(w, " \t")) {
			return fmt.Errorf("argument %d is empty or holds a space, which cmd cannot pass after a program path with a space", i)
		}
		for _, r := range w {
			if r < 0x20 || r == 0x7f {
				return fmt.Errorf("argument %d holds a control character, which cannot reach a batch file intact", i)
			}
		}
		if strings.ContainsAny(w, `%"`) {
			return fmt.Errorf("argument %d holds a %% sign or a double quote, which cannot reach a batch file intact", i)
		}
		quoted := i > 0 && !quotedProgram && strings.ContainsAny(w, " \t")
		if !quoted && strings.ContainsAny(w, "&|<>^()!") {
			return fmt.Errorf("argument %d holds one of & | < > ^ ( ) !, which cannot reach a batch file intact", i)
		}
	}
	return nil
}
