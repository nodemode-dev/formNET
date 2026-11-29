package server

import "net/http"

// notices answers GET /api/notices with THIRD-PARTY-NOTICES.txt, the licence
// text of every third-party component FormNET ships, embedded in the binary
// (embed.go) and shown in Preferences, General, About.
func (s *handler) notices(w http.ResponseWriter, r *http.Request) {
	if len(s.ThirdParty) == 0 {
		writeError(w, http.StatusNotFound, "the third-party notices are not in this build")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(s.ThirdParty)
}
