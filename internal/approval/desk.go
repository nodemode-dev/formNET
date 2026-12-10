// Package approval is the question FormNET's window asks before an outside
// agent, through formnet mcp, changes the recording or the proxy or exports
// it. The MCP host asks too; this is the second question, asked by FormNET
// itself, in its own window, so a host that approves tools on its own
// cannot clear a recording or open HTTPS without the person seeing it.
//
// The server asks, not the agent: every change an agent's key reaches is
// held at the API until the window answers it (internal/server). The window
// answers deny, once, or always; always holds for that one action until
// FormNET stops, and is never kept on disk.
//
// A request waits until a window answers it, the wait runs out, or the
// caller goes away. With no window listening it is refused at once, since
// nobody could answer.
package approval

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

// The actions a window can be asked about.
const (
	ClearFlows      = "clear_flows"
	SetInterception = "set_interception"
	SetPassthrough  = "set_passthrough"
	ExportHAR       = "export_har"
)

// Outcomes of a request.
const (
	Approved  = "approved"
	Declined  = "declined"
	Timeout   = "timeout"
	Withdrawn = "withdrawn" // the caller stopped waiting
)

// The window's answers.
const (
	AnswerDeny   = "deny"
	AnswerOnce   = "once"
	AnswerAlways = "always"
)

// Answers are the window's answers, in the order it offers them.
var Answers = []string{AnswerDeny, AnswerOnce, AnswerAlways}

// DefaultWait is how long a request waits for its answer.
const DefaultWait = 90 * time.Second

// Event types sent on the window's stream.
const (
	EventAsked = "approval.asked"
	EventDone  = "approval.done"
)

var (
	// ErrNoWindow is a request made while no window listens.
	ErrNoWindow = errors.New("no FormNET window is open to ask; open FormNET (or run formnet open) and try again")
	// ErrBusy is a request made while too many wait.
	ErrBusy = errors.New("too many questions are waiting in the FormNET window; answer them first")
	// ErrWaiting is a request for an action that already has a question waiting.
	ErrWaiting = errors.New("a question for this action is already waiting in the FormNET window; wait for its answer before asking again")
	// ErrUnknown is an answer to a request that is not waiting.
	ErrUnknown = errors.New("no such question is waiting; it was answered, withdrawn or ran out of time")
)

// Request is what the window shows: the action and its details.
type Request struct {
	Action   string            `json:"action"`
	Mode     string            `json:"mode,omitempty"`      // set_interception: auto, on or off
	Patterns []string          `json:"patterns,omitempty"`  // set_passthrough: the whole new list
	FileName string            `json:"file_name,omitempty"` // export_har
	Filters  map[string]string `json:"filters,omitempty"`   // export_har: the filters that choose the flows
	Flows    int               `json:"flows,omitempty"`     // clear_flows: how many would go
	Client   string            `json:"client,omitempty"`    // who asks; set by the server, never by the caller
}

// Validate refuses a request the window could not show faithfully.
func (r Request) Validate() error {
	switch r.Action {
	case ClearFlows, ExportHAR, SetPassthrough:
	case SetInterception:
		if !slices.Contains([]string{"auto", "on", "off"}, r.Mode) {
			return errors.New("mode must be auto, on or off")
		}
	default:
		return fmt.Errorf("action must be %s, %s, %s or %s", ClearFlows, SetInterception, SetPassthrough, ExportHAR)
	}
	if len(r.Patterns) > 200 || len(r.Filters) > 20 || len(r.FileName) > 100 || len(r.Client) > 64 || r.Flows < 0 {
		return errors.New("the request is larger than the window shows")
	}
	for _, p := range r.Patterns {
		if len(p) > 253 {
			return errors.New("a pattern is longer than 253 characters")
		}
	}
	for k, v := range r.Filters {
		if len(k) > 32 || len(v) > 300 {
			return errors.New("a filter is longer than the window shows")
		}
	}
	return nil
}

// Pending is a request waiting for an answer.
type Pending struct {
	ID string `json:"id"`
	Request
	Asked    time.Time `json:"asked"`
	Deadline time.Time `json:"deadline"`
	Offers   []string  `json:"offers"`
}

// Event is one change on the desk, for the window's stream.
type Event struct {
	Type    string   `json:"type"`
	ID      string   `json:"id"`
	Pending *Pending `json:"pending,omitempty"` // asked
	Outcome string   `json:"outcome,omitempty"` // done
}

type entry struct {
	p    Pending
	done chan string
}

// Desk holds the waiting requests and the windows listening for them.
type Desk struct {
	// Wait bounds how long a request waits; zero means DefaultWait.
	Wait time.Duration
	// Max bounds how many wait at once; zero means 8.
	Max int

	mu      sync.Mutex
	pending map[string]*entry
	subs    map[chan Event]struct{}
	always  map[string]bool // actions answered always, for this run only
}

// NewDesk returns an empty desk.
func NewDesk() *Desk {
	return &Desk{pending: map[string]*entry{}, subs: map[chan Event]struct{}{}, always: map[string]bool{}}
}

func (d *Desk) wait() time.Duration {
	if d.Wait > 0 {
		return d.Wait
	}
	return DefaultWait
}

func (d *Desk) max() int {
	if d.Max > 0 {
		return d.Max
	}
	return 8
}

// WaitFor is how long a request waits for its answer.
func (d *Desk) WaitFor() time.Duration { return d.wait() }

// Ask shows req in every listening window and waits for the answer. It
// returns Approved, Declined, Timeout or Withdrawn, or an error when the
// request could not be asked. An action the window answered always for
// is approved without asking again.
func (d *Desk) Ask(ctx context.Context, req Request) (string, error) {
	if err := req.Validate(); err != nil {
		return "", err
	}
	if d.Allowed(req.Action) {
		return Approved, nil
	}
	e, err := d.add(req)
	if err != nil {
		return "", err
	}
	timer := time.NewTimer(time.Until(e.p.Deadline))
	defer timer.Stop()
	select {
	case outcome := <-e.done:
		return outcome, nil
	case <-timer.C:
		return d.end(e, Timeout), nil
	case <-ctx.Done():
		return d.end(e, Withdrawn), nil
	}
}

func (d *Desk) add(req Request) (*entry, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.subs) == 0 {
		return nil, ErrNoWindow
	}
	if len(d.pending) >= d.max() {
		return nil, ErrBusy
	}
	for _, e := range d.pending {
		if e.p.Action == req.Action {
			return nil, ErrWaiting
		}
	}
	now := time.Now().UTC()
	e := &entry{p: Pending{ID: newID(), Request: req, Asked: now, Deadline: now.Add(d.wait()), Offers: Answers}, done: make(chan string, 1)}
	d.pending[e.p.ID] = e
	p := e.p
	d.broadcast(Event{Type: EventAsked, ID: p.ID, Pending: &p})
	return e, nil
}

// end takes a request off the desk with outcome, unless an answer came
// first, and returns the outcome that stands.
func (d *Desk) end(e *entry, outcome string) string {
	d.mu.Lock()
	if _, ok := d.pending[e.p.ID]; ok {
		delete(d.pending, e.p.ID)
		d.broadcast(Event{Type: EventDone, ID: e.p.ID, Outcome: outcome})
		d.mu.Unlock()
		return outcome
	}
	d.mu.Unlock()
	return <-e.done
}

// ErrAnswer is an answer that is not one of Answers.
var ErrAnswer = errors.New("answer must be deny, once or always")

// Decide answers a waiting request with deny, once or always. Always
// approves this request and every later one for the same action until
// FormNET stops.
func (d *Desk) Decide(id, answer string) (string, error) {
	if !slices.Contains(Answers, answer) {
		return "", ErrAnswer
	}
	outcome := Declined
	if answer != AnswerDeny {
		outcome = Approved
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	e, ok := d.pending[id]
	if !ok {
		return "", ErrUnknown
	}
	delete(d.pending, id)
	if answer == AnswerAlways {
		d.always[e.p.Action] = true
	}
	e.done <- outcome
	d.broadcast(Event{Type: EventDone, ID: id, Outcome: outcome})
	return outcome, nil
}

// Allowed reports whether the window answered always for action in this run.
func (d *Desk) Allowed(action string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.always[action]
}

// Listening reports whether a window is listening for questions.
func (d *Desk) Listening() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.subs) > 0
}

// List returns the waiting requests, oldest first.
func (d *Desk) List() []Pending {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]Pending, 0, len(d.pending))
	for _, e := range d.pending {
		out = append(out, e.p)
	}
	slices.SortFunc(out, func(a, b Pending) int { return a.Asked.Compare(b.Asked) })
	return out
}

// Subscribe registers a listening window until ctx ends. An event the
// window is too slow to take is dropped; the window reads List again.
func (d *Desk) Subscribe(ctx context.Context) <-chan Event {
	ch := make(chan Event, 32)
	d.mu.Lock()
	d.subs[ch] = struct{}{}
	d.mu.Unlock()
	go func() {
		<-ctx.Done()
		d.mu.Lock()
		delete(d.subs, ch)
		d.mu.Unlock()
	}()
	return ch
}

// broadcast sends e to every window; d.mu is held.
func (d *Desk) broadcast(e Event) {
	for ch := range d.subs {
		select {
		case ch <- e:
		default:
		}
	}
}

func newID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
