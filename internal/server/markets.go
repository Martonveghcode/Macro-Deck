package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"macrodeck/internal/config"
)

type quote struct {
	Symbol string   `json:"symbol"`
	Price  float64  `json:"price"`
	Change *float64 `json:"change,omitempty"`
	At     int64    `json:"at"`
	Stale  bool     `json:"stale,omitempty"`
}
type marketSnapshot struct {
	Quotes []quote `json:"quotes"`
	Next   int64   `json:"next"`
}
type cachedQuote struct {
	quote   quote
	updated time.Time
}
type marketCache struct {
	mu     sync.Mutex
	values map[string]cachedQuote
	client *http.Client
}

var quotesClient = &http.Client{Timeout: 3200 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (e *Editor) marketData(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	settings := e.deck.MarketFeed()
	e.mu.Unlock()
	if len(settings.Symbols) == 0 {
		http.NotFound(w, r)
		return
	}
	if r.Method == "POST" {
		var body struct{ Symbols []string }
		if !readJSON(w, r, 1024, &body) {
			return
		}
		allowed := map[string]bool{}
		for _, s := range settings.Symbols {
			allowed[s] = true
		}
		settings.Symbols = nil
		for _, s := range body.Symbols {
			if allowed[s] {
				settings.Symbols = append(settings.Symbols, s)
				delete(allowed, s)
			}
		}
	}
	if len(settings.Symbols) > 12 {
		http.Error(w, "Request quotes in batches of 12 or fewer", 400)
		return
	}
	reply(w, 200, e.markets.load(r.Context(), settings))
}

// A single refresh runs at a time across paired browsers. Cache individual
// symbols so switching tabs or editing a watchlist reuses existing quotes.
func (c *marketCache) load(parent context.Context, m config.MarketSettings) marketSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	if parent.Err() != nil {
		return marketSnapshot{}
	}
	if c.values == nil {
		c.values = map[string]cachedQuote{}
	}
	now := time.Now()
	interval := time.Duration(m.Minutes) * time.Minute
	if len(c.values) > 1024 {
		for s, v := range c.values {
			if now.Sub(v.updated) > 24*time.Hour {
				delete(c.values, s)
			}
		}
	}
	expiry := func(v cachedQuote) time.Time {
		if v.quote.Stale || v.quote.Price <= 0 {
			return v.updated.Add(5 * time.Minute)
		}
		return v.updated.Add(interval)
	}
	ctx, cancel := context.WithTimeout(parent, 3500*time.Millisecond)
	defer cancel()
	client := c.client
	if client == nil {
		client = quotesClient
	}
	next := marketSnapshot{Quotes: make([]quote, len(m.Symbols)), Next: now.Add(interval).UnixMilli()}
	var wg sync.WaitGroup
	limit := make(chan struct{}, 4)
	for i, s := range m.Symbols {
		old := c.values[s]
		if due := expiry(old); now.Before(due) {
			next.Quotes[i] = old.quote
			next.Next = min(next.Next, due.UnixMilli())
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			if parent.Err() != nil {
				return
			}
			q := fetchQuote(ctx, client, s)
			if q.Price <= 0 && old.quote.Price > 0 {
				q = old.quote
				q.Stale = true
			}
			next.Quotes[i] = q
		}()
	}
	wg.Wait()
	// Never cache a failed quote when the display has left this tab.
	if parent.Err() != nil {
		return marketSnapshot{}
	}
	for _, q := range next.Quotes {
		if !now.Before(expiry(c.values[q.Symbol])) {
			entry := cachedQuote{q, now}
			c.values[q.Symbol] = entry
			next.Next = min(next.Next, expiry(entry).UnixMilli())
		}
	}
	return next
}

type tickerMatch struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange string `json:"exchange"`
	Kind     string `json:"kind"`
}

// Only the authenticated local settings editor has access to search.
func (e *Editor) searchMarkets(w http.ResponseWriter, r *http.Request) {
	var body struct{ Query string }
	if !readJSON(w, r, 1024, &body) {
		return
	}
	query := strings.TrimSpace(body.Query)
	if query == "" || len(query) > 256 {
		http.Error(w, "Enter a company or ticker", 400)
		return
	}
	endpoint := "https://query1.finance.yahoo.com/v1/finance/search?quotesCount=8&newsCount=0&listsCount=0&q=" + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		http.Error(w, "Invalid query", 400)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) MacroDeck/2.2")
	client := e.markets.client
	if client == nil {
		client = quotesClient
	}
	res, err := client.Do(req)
	const unavailable = "Yahoo search is unavailable. Enter an exact symbol instead."
	if err != nil {
		http.Error(w, unavailable, 502)
		return
	}
	defer res.Body.Close()
	var data struct {
		Quotes []struct{ Symbol, Shortname, Longname, ExchDisp, QuoteType string }
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 256<<10)).Decode(&data) != nil {
		http.Error(w, unavailable, 502)
		return
	}
	matches := []tickerMatch{}
	seen := map[string]bool{}
	for _, q := range data.Quotes {
		if !config.ValidTicker(q.Symbol) || seen[q.Symbol] {
			continue
		}
		name := q.Shortname
		if name == "" {
			name = q.Longname
		}
		matches = append(matches, tickerMatch{q.Symbol, name, q.ExchDisp, q.QuoteType})
		seen[q.Symbol] = true
		if len(matches) == 8 {
			break
		}
	}
	reply(w, 200, matches)
}

func fetchQuote(ctx context.Context, client *http.Client, symbol string) quote {
	q := quote{Symbol: symbol}
	endpoint := "https://query1.finance.yahoo.com/v8/finance/chart/" + url.PathEscape(symbol) + "?interval=1d&range=5d"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return q
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) MacroDeck/2.2")
	res, err := client.Do(req)
	if err != nil {
		return q
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return q
	}
	var body struct {
		Chart struct {
			Result []struct {
				Meta struct {
					RegularMarketPrice float64
					RegularMarketTime  int64
					GMTOffset          int64
				}
				Timestamp  []int64
				Indicators struct{ Quote []struct{ Close []*float64 } }
			}
		}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 512<<10)).Decode(&body) != nil || len(body.Chart.Result) == 0 {
		return q
	}
	series := body.Chart.Result[0]
	if series.Meta.RegularMarketPrice <= 0 || series.Meta.RegularMarketTime <= 0 {
		return q
	}
	q.Price, q.At = series.Meta.RegularMarketPrice, series.Meta.RegularMarketTime
	if len(series.Indicators.Quote) > 0 {
		closes := series.Indicators.Quote[0].Close
		day := func(t int64) int64 { return (t + series.Meta.GMTOffset) / 86400 }
		for i := min(len(closes), len(series.Timestamp)) - 1; i >= 0; i-- {
			if day(series.Timestamp[i]) >= day(q.At) || closes[i] == nil || *closes[i] <= 0 {
				continue
			}
			ch := (q.Price / *closes[i] - 1) * 100
			q.Change = &ch
			break
		}
	}
	return q
}
