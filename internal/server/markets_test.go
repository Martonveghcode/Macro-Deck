package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"macrodeck/internal/config"
)

type marketTransport func(*http.Request) (*http.Response, error)

func (f marketTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMarketRefresh(t *testing.T) {
	var calls atomic.Int32
	client := &http.Client{Transport: marketTransport(func(req *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if calls.Add(1) > 1 {
			w.WriteHeader(503)
		} else {
			fmt.Fprint(w, `{"chart":{"result":[{"meta":{"regularMarketPrice":105,"regularMarketTime":345604},"timestamp":[172800,259200,345600],"indicators":{"quote":[{"close":[100,null,105]}]}}]}}`)
		}
		return w.Result(), nil
	})}
	cache := marketCache{client: client}
	m := config.MarketSettings{Symbols: []string{"^GSPC"}, Minutes: 30}
	for range 2 {
		q := cache.load(m).Quotes[0]
		if q.Price != 105 || q.Change == nil || *q.Change < 4.99 || *q.Change > 5.01 || q.Stale {
			t.Fatal(q)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate refresh")
	}
	cache.last.Next = 0
	if q := cache.load(m).Quotes[0]; !q.Stale || q.Price != 105 {
		t.Fatal(q)
	}
}
