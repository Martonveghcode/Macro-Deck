package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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
		q := cache.load(t.Context(), m).Quotes[0]
		if q.Price != 105 || q.Change == nil || *q.Change < 4.99 || *q.Change > 5.01 || q.Stale {
			t.Fatal(q)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate refresh")
	}
	cache.values["^GSPC"] = cachedQuote{quote: cache.values["^GSPC"].quote}
	if q := cache.load(t.Context(), m).Quotes[0]; !q.Stale || q.Price != 105 {
		t.Fatal(q)
	}
}
func TestMarketCancelOnTabExit(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	cache := marketCache{client: &http.Client{Transport: marketTransport(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		cancel()
		if req.Context().Err() == nil {
			t.Error("quote request outlived tab")
		}
		return nil, context.Canceled
	})}}
	cache.load(ctx, config.MarketSettings{Symbols: []string{"A", "B", "C", "D", "E", "F"}, Minutes: 5})
	if calls.Load() < 1 || calls.Load() > 4 || len(cache.values) != 0 {
		t.Fatal("abandoned quotes started queued requests or populated cache", calls.Load())
	}
}

func TestLocalSearch(t *testing.T) {
	ed := Editor{}
	ed.markets.client = &http.Client{Transport: marketTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "query1.finance.yahoo.com" || req.URL.Query().Get("q") != "S&P 500" || req.URL.Query().Get("newsCount") != "0" {
			t.Error("wrong Yahoo query")
		}
		w := httptest.NewRecorder()
		fmt.Fprint(w, `{"quotes":[{"symbol":"^GSPC","shortname":"S&P 500","exchDisp":"SNP","quoteType":"INDEX"},{"symbol":"^GSPC"},{"symbol":"../x"}]}`)
		return w.Result(), nil
	})}
	mux := http.NewServeMux()
	ed.routes(mux)
	r := httptest.NewRequest("POST", "/api/markets/search", strings.NewReader(`{"query":"S&P 500"}`))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var matches []tickerMatch
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &matches) != nil || len(matches) != 1 || matches[0].Symbol != "^GSPC" || matches[0].Exchange != "SNP" {
		t.Fatal("unexpected search response", w.Body)
	}
}

func TestVisibleMarketRequests(t *testing.T) {
	ed := Editor{}
	ed.deck.Display = &config.Display{Widgets: []config.Widget{{Kind: "stocks", Stocks: &config.StockOptions{Symbols: []string{"A", "B", "C"}}}}}
	var calls atomic.Int32
	ed.markets.client = &http.Client{Transport: marketTransport(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		w := httptest.NewRecorder()
		fmt.Fprint(w, `{"chart":{"result":[{"meta":{"regularMarketPrice":123,"regularMarketTime":345604}}]}}`)
		return w.Result(), nil
	})}
	for _, body := range []string{`{"symbols":["A","D","B","A"]}`, `{"symbols":["B","C"]}`} {
		w := httptest.NewRecorder()
		ed.marketData(w, httptest.NewRequest("POST", "/api/markets", strings.NewReader(body)))
		var data marketSnapshot
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.Quotes) != 2 || data.Quotes[1].Price != 123 {
			t.Fatal("bad quote subset", w.Body)
		}
	}
	if calls.Load() != 3 {
		t.Fatal("unexpected requests", calls.Load())
	}
}
