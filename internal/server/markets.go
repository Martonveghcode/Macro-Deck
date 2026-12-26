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
type marketCache struct {
	mu      sync.Mutex
	key     string
	minutes int
	last    marketSnapshot
	client  *http.Client
}

var quotesClient = &http.Client{Timeout: 3200 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (e *Editor) marketData(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	settings := e.deck.Markets
	enabled := settings != nil && e.deck.Assigned(config.StockSlot)
	e.mu.Unlock()
	if !enabled {
		http.NotFound(w, r)
		return
	}
	reply(w, 200, e.markets.load(*settings))
}

// The PC contacts the provider only on a visible widget's request. All paired
// clients share a single refresh. Never accept provider URLs from a browser.
func (c *marketCache) load(m config.MarketSettings) marketSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := strings.Join(m.Symbols, ",")
	now := time.Now()
	if key == c.key && m.Minutes == c.minutes && now.UnixMilli() < c.last.Next {
		return c.last
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3500*time.Millisecond)
	defer cancel()
	client := c.client
	if client == nil {
		client = quotesClient
	}
	next := marketSnapshot{Quotes: make([]quote, len(m.Symbols)), Next: now.Add(time.Duration(m.Minutes) * time.Minute).UnixMilli()}
	var wg sync.WaitGroup
	limit := make(chan struct{}, 4)
	for i, s := range m.Symbols {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			q := fetchQuote(ctx, client, s)
			if q.Price <= 0 {
				for _, old := range c.last.Quotes {
					if old.Symbol == s {
						q = old
						q.Stale = true
						break
					}
				}
			}
			next.Quotes[i] = q
		}()
	}
	wg.Wait()
	for _, q := range next.Quotes {
		if q.Stale || q.Price <= 0 {
			next.Next = now.Add(5 * time.Minute).UnixMilli()
			break
		}
	}
	c.key, c.minutes, c.last = key, m.Minutes, next
	return next
}
func fetchQuote(ctx context.Context, client *http.Client, symbol string) quote {
	q := quote{Symbol: symbol}
	endpoint := "https://query1.finance.yahoo.com/v8/finance/chart/" + url.PathEscape(symbol) + "?interval=1d&range=5d"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return q
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) MacroDeck/1.0")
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
