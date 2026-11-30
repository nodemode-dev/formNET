package approval

import (
	"context"
	"errors"
	"testing"
	"time"
)

func listening(t *testing.T, d *Desk) <-chan Event {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return d.Subscribe(ctx)
}

func TestAskWithoutWindowIsRefused(t *testing.T) {
	_, err := NewDesk().Ask(context.Background(), Request{Action: ClearFlows})
	if !errors.Is(err, ErrNoWindow) {
		t.Fatalf("got %v", err)
	}
}

func TestWindowApprovesAndDeclines(t *testing.T) {
	d := NewDesk()
	events := listening(t, d)
	for _, approve := range []bool{true, false} {
		got := make(chan string, 1)
		go func() {
			o, err := d.Ask(context.Background(), Request{Action: SetInterception, Mode: "on", Client: "formnet mcp"})
			if err != nil {
				t.Error(err)
			}
			got <- o
		}()
		e := <-events
		if e.Type != EventAsked || e.Pending == nil || e.Pending.Mode != "on" || len(d.List()) != 1 {
			t.Fatalf("asked event: %+v", e)
		}
		if _, err := d.Decide(e.ID, approve); err != nil {
			t.Fatal(err)
		}
		want := Declined
		if approve {
			want = Approved
		}
		if o := <-got; o != want {
			t.Fatalf("outcome %s, want %s", o, want)
		}
		if done := <-events; done.Type != EventDone || done.Outcome != want || len(d.List()) != 0 {
			t.Fatalf("done event: %+v", done)
		}
		if _, err := d.Decide(e.ID, true); !errors.Is(err, ErrUnknown) {
			t.Fatalf("a second answer must be refused: %v", err)
		}
	}
}

func TestUnansweredQuestionTimesOutAndWithdraws(t *testing.T) {
	d := NewDesk()
	d.Wait = 30 * time.Millisecond
	events := listening(t, d)
	if o, err := d.Ask(context.Background(), Request{Action: ExportHAR, FileName: "a.har"}); err != nil || o != Timeout {
		t.Fatalf("%s %v", o, err)
	}
	<-events
	if e := <-events; e.Outcome != Timeout {
		t.Fatalf("%+v", e)
	}
	d.Wait = time.Minute
	ctx, cancel := context.WithCancel(context.Background())
	go func() { <-events; cancel() }()
	if o, _ := d.Ask(ctx, Request{Action: ClearFlows}); o != Withdrawn {
		t.Fatalf("got %s", o)
	}
}

func TestRequestsAreValidatedAndBounded(t *testing.T) {
	d := NewDesk()
	d.Max = 1
	listening(t, d)
	for _, r := range []Request{{Action: "delete_everything"}, {Action: SetInterception, Mode: "maybe"}, {Action: SetPassthrough, Patterns: make([]string, 201)}} {
		if _, err := d.Ask(context.Background(), r); err == nil || errors.Is(err, ErrNoWindow) {
			t.Fatalf("%+v: %v", r, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _, _ = d.Ask(ctx, Request{Action: ClearFlows}) }()
	for len(d.List()) == 0 {
		time.Sleep(time.Millisecond)
	}
	if _, err := d.Ask(context.Background(), Request{Action: ClearFlows}); !errors.Is(err, ErrBusy) {
		t.Fatalf("got %v", err)
	}
}
