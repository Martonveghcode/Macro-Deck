package macros

import (
	"context"
	"errors"
	"macrodeck/internal/config"
	"macrodeck/internal/state"
	"sync/atomic"
	"testing"
	"time"
)

type actionFn func(context.Context, config.Action) error

func (r actionFn) Run(c context.Context, a config.Action) error { return r(c, a) }

type playerFn func(context.Context, string) error

func (p playerFn) Control(c context.Context, name string) error { return p(c, name) }

type results chan state.Result

func (r results) Result(f state.Result) { r <- f }
func (r results) expect(t *testing.T, want string) state.Result {
	t.Helper()
	select {
	case got := <-r:
		if got.Status != want {
			t.Fatalf("expected %s got %v", want, got)
		}
		return got
	case <-time.After(time.Second):
		t.Fatal("no execution result")
		return state.Result{}
	}
}
func deck(live bool) config.Deck {
	return config.Deck{Live: live, Timeout: 300, Workers: 1, Macros: []config.Macro{
		{Button: config.Button{ID: "demo"}, Action: config.Action{Type: "website", Value: "https://example.org/"}}}}
}
func TestRouting(t *testing.T) {
	for _, test := range []struct {
		id     string
		live   bool
		status string
	}{{"demo", false, "simulated"}, {"media:toggle", false, "simulated"}, {"media:previous", true, "success"}, {"demo", true, "success"}, {"media:next", true, "failed"}} {
		t.Run(test.id+"-"+test.status, func(t *testing.T) {
			ch := make(results, 4)
			var calls atomic.Int32
			run := actionFn(func(ctx context.Context, a config.Action) error {
				calls.Add(1)
				if a != deck(true).Macros[0].Action {
					t.Error("wrong value")
				}
				return nil
			})
			p := playerFn(func(ctx context.Context, name string) error {
				calls.Add(1)
				if "media:"+name != test.id {
					t.Error("wrong control")
				}
				if name == "next" {
					return errors.New("unavailable")
				}
				return nil
			})
			e := New(deck(test.live), run, p, ch)
			if _, err := e.Start("unknown"); !errors.Is(err, ErrUnknown) {
				t.Fatal(err)
			}
			id, err := e.Start(test.id)
			if err != nil {
				t.Fatal(err)
			}
			ch.expect(t, "running")
			if ch.expect(t, test.status).Run != id {
				t.Fatal("wrong run")
			}
			if err := e.Shutdown(context.Background()); err != nil {
				t.Fatal(err)
			}
			if (calls.Load() == 1) != test.live {
				t.Fatalf("unexpected native call count %d", calls.Load())
			}
			if _, err := e.Start(test.id); !errors.Is(err, ErrStopped) {
				t.Fatal("accepted after shutdown")
			}
		})
	}
}
func TestBoundedTimeoutAndCancellation(t *testing.T) {
	for _, want := range []string{"timeout", "cancelled"} {
		t.Run(want, func(t *testing.T) {
			ch := make(results, 4)
			gate := make(chan struct{})
			entered := make(chan struct{})
			e := New(deck(true), actionFn(func(context.Context, config.Action) error { close(entered); <-gate; return nil }), nil, ch)
			id, err := e.Start("demo")
			if err != nil {
				t.Fatal(err)
			}
			<-entered
			ch.expect(t, "running")
			if e.Cancel("demo", id+1) {
				t.Fatal("cancelled wrong job")
			}
			if want == "cancelled" && !e.Cancel("demo", id) {
				t.Fatal("not cancelled")
			}
			ch.expect(t, want)
			if _, err = e.Start("media:next"); !errors.Is(err, ErrBusy) {
				t.Fatal("timed out call lost worker slot")
			}
			close(gate)
			if err = e.Shutdown(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
