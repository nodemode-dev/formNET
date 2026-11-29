// Package formnet embeds the built web client and the third-party notices into the binary.
package formnet

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var dist embed.FS

//go:embed THIRD-PARTY-NOTICES.txt
var notices []byte

// ThirdPartyNotices is THIRD-PARTY-NOTICES.txt (tools/notices.py), the licence
// text of every third-party component FormNET ships, served at GET /api/notices.
func ThirdPartyNotices() []byte { return notices }

// Dist is the built web client, served at the root of the API server.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "web/dist")
	if err != nil {
		panic(err)
	}
	return sub
}
