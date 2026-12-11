package terminal

import "time"

const (
	pasteOn  = "\x1b[200~"
	pasteOff = "\x1b[201~"
)

func paste(text string) []byte { return []byte(pasteOn + text + pasteOff + "\r") }

func (s *Session) typeWhenReady(text string, limit time.Duration) {
	go func() {
		started, seen, still := time.Now(), -1, time.Duration(0)
		for time.Since(started) < limit {
			time.Sleep(300 * time.Millisecond)
			s.mu.Lock()
			alive, closed, now := s.alive, s.closed, s.total
			s.mu.Unlock()
			if !alive || closed {
				return
			}
			if now > 0 && now == seen {
				still += 300 * time.Millisecond
			} else {
				still = 0
			}
			seen = now
			if still >= 1500*time.Millisecond {
				s.write(paste(text))
				return
			}
		}
	}()
}
