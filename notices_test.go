package formnet

import (
	"bytes"
	"os"
	"testing"
)

func TestTheBinaryCarriesTheThirdPartyNoticesFile(t *testing.T) {
	want, err := os.ReadFile("THIRD-PARTY-NOTICES.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := ThirdPartyNotices()
	if len(got) == 0 || !bytes.Equal(got, want) {
		t.Fatalf("embedded %d bytes, file %d bytes", len(got), len(want))
	}
	for _, section := range []string{"\nruntime: go ", "\ngo: golang.org/x/sys ", "\nnpm: @xterm/xterm ", "\ncrate: tauri "} {
		if !bytes.Contains(got, []byte(section)) {
			t.Fatalf("no %q section", section)
		}
	}
}
