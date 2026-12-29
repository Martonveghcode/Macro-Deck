package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	ical "github.com/emersion/go-ical"
	"macrodeck/internal/config"
	"macrodeck/internal/secret"
)

type appointment struct {
	Color       string    `json:"color,omitempty"`
	Calendar    string    `json:"calendar,omitempty"`
	Title       string    `json:"title"`
	Location    string    `json:"location,omitempty"`
	Description string    `json:"description,omitempty"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	AllDay      bool      `json:"allDay"`
}
type calendarSource struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	URL   string `json:"url,omitempty"`
}
type calendarCache struct {
	feed    *ical.Calendar
	updated time.Time
}
type calendarFeed struct {
	mu    sync.Mutex
	file  string
	cache map[string]calendarCache
}

var calendarColor = regexp.MustCompile("^#[a-fA-F0-9]{6}$")

const calendarPurpose = "MacroDeck Google Calendar"

func (c *calendarFeed) sources() ([]calendarSource, error) {
	data, err := os.ReadFile(c.file)
	if os.IsNotExist(err) {
		return []calendarSource{}, nil
	}
	if err != nil {
		return nil, err
	}
	raw, err := secret.Protect(data, calendarPurpose, false)
	defer clear(raw)
	if err != nil {
		return nil, err
	}
	if googleFeed(string(raw)) {
		return []calendarSource{{"original", "Calendar 1", "#4285f4", string(raw)}}, nil
	}
	var sources []calendarSource
	if err = json.Unmarshal(raw, &sources); err != nil {
		return nil, err
	}
	for _, src := range sources {
		if !googleFeed(src.URL) || !calendarColor.MatchString(src.Color) {
			return nil, errors.New("invalid calendar")
		}
	}
	return sources, nil
}
func (c *calendarFeed) save(sources []calendarSource) error {
	if len(sources) == 0 {
		err := os.Remove(c.file)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	data, err := json.Marshal(sources)
	if err != nil {
		return err
	}
	defer clear(data)
	protected, err := secret.Protect(data, calendarPurpose, true)
	if err != nil {
		return err
	}
	return config.Replace(c.file, protected)
}
func googleFeed(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "calendar.google.com" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && strings.HasPrefix(u.Path, "/calendar/ical/") && strings.HasSuffix(u.Path, "/basic.ics") && !strings.Contains(u.Path, "..")
}

func (c *calendarFeed) status(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	sources, err := c.sources()
	if err != nil {
		http.Error(w, "Could not read saved calendars.", 500)
		return
	}
	for i := range sources {
		sources[i].URL = ""
	}
	reply(w, 200, map[string]any{"connected": len(sources) > 0, "sources": sources})
}
func (c *calendarFeed) configure(w http.ResponseWriter, r *http.Request) {
	var body struct {
		calendarSource
		Disconnect bool
	}
	if !readJSON(w, r, 4096, &body) {
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(20 * time.Second))
	body.URL = strings.TrimSpace(body.URL)
	body.Name = strings.TrimSpace(body.Name)
	if len(body.Name) > 240 || body.Color != "" && !calendarColor.MatchString(body.Color) {
		http.Error(w, "Invalid name or color.", 400)
		return
	}
	var feed *downloadedCalendar
	if !body.Disconnect && body.ID == "" {
		if !googleFeed(body.URL) {
			http.Error(w, "Use the Google Calendar iCal address ending in basic.ics", 400)
			return
		}
		var err error
		feed, err = fetchCalendar(r.Context(), body.URL)
		if err != nil {
			http.Error(w, "Could not read that Google calendar. Check the iCal address.", 400)
			return
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	sources, err := c.sources()
	if err != nil {
		http.Error(w, "Could not read saved calendars.", 500)
		return
	}
	c.loadCache(sources)
	id := body.ID
	disconnectedURL := ""
	if body.Disconnect || id != "" {
		index := -1
		for i, s := range sources {
			if s.ID == id || id == "" && len(sources) == 1 {
				index = i
				id = s.ID
				break
			}
		}
		if index < 0 {
			http.Error(w, "Calendar not found.", 404)
			return
		}
		if body.Disconnect {
			disconnectedURL = sources[index].URL
			sources = append(sources[:index], sources[index+1:]...)
		} else {
			if body.Name != "" {
				sources[index].Name = body.Name
			}
			if body.Color != "" {
				sources[index].Color = body.Color
			}
		}
	} else {
		for _, s := range sources {
			if s.URL == body.URL {
				http.Error(w, "Calendar already connected.", 409)
				return
			}
		}
		var key [12]byte
		rand.Read(key[:])
		id = hex.EncodeToString(key[:])
		body.ID = id
		if body.Name == "" {
			body.Name = "Calendar " + strconv.Itoa(len(sources)+1)
		}
		if body.Color == "" {
			body.Color = "#4285f4"
		}
		sources = append(sources, body.calendarSource)
	}
	if c.save(sources) != nil {
		http.Error(w, "Could not save calendars.", 500)
		return
	}
	if body.Disconnect {
		delete(c.cache, id)
		_ = os.Remove(icalCachePath(c.file, disconnectedURL))
	} else if feed != nil {
		updated := time.Now()
		c.cache[id] = calendarCache{feed.calendar, updated}
		saveICalFeed(c.file, body.URL, feed.data, updated)
	}
	w.WriteHeader(204)
}

func (c *calendarFeed) loadCache(sources []calendarSource) {
	if c.cache != nil {
		return
	}
	c.cache = make(map[string]calendarCache, len(sources))
	for _, src := range sources {
		if feed, updated := loadICalFeed(c.file, src.URL); feed != nil {
			c.cache[src.ID] = calendarCache{feed, updated}
		}
	}
}

func calendarDay(now time.Time) time.Time {
	year, month, day := now.In(time.Local).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

func calendarCachePeriod(now time.Time) time.Time {
	day := calendarDay(now)
	evening := time.Date(day.Year(), day.Month(), day.Day(), 17, 0, 0, 0, time.Local)
	if now.Before(evening) {
		return day
	}
	return evening
}

func calendarWindow(r *http.Request, now time.Time) (from, to time.Time, err error) {
	if r.URL.RawQuery == "" {
		day := calendarDay(now)
		return day.AddDate(0, 0, -8), day.AddDate(0, 0, 9), nil
	}
	query, parseErr := url.ParseQuery(r.URL.RawQuery)
	if parseErr != nil || len(query) != 2 || len(query["from"]) != 1 || len(query["to"]) != 1 {
		return time.Time{}, time.Time{}, errors.New("Invalid calendar date range.")
	}
	from, startErr := time.Parse(time.RFC3339, query.Get("from"))
	to, endErr := time.Parse(time.RFC3339, query.Get("to"))
	// Allow a seven-day window that crosses a daylight saving transition.
	if startErr != nil || endErr != nil || !to.After(from) || to.Sub(from) > 8*24*time.Hour {
		return time.Time{}, time.Time{}, errors.New("Invalid calendar date range.")
	}
	return from, to, nil
}

// Refresh independent feeds together. Keep the last good events for a feed
// that fails, and never let a single failure erase the other calendars.
func (c *calendarFeed) read(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(20 * time.Second))
	force := r.Method == http.MethodPost
	now := time.Now()
	from, to, err := calendarWindow(r, now)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	sources, err := c.sources()
	if err != nil || len(sources) == 0 {
		http.Error(w, "Connect Google Calendar in Widgets.", 409)
		return
	}
	c.loadCache(sources)
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	period := calendarCachePeriod(now)
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	fresh := make([]*downloadedCalendar, len(sources))
	for i, src := range sources {
		if !force && calendarCachePeriod(c.cache[src.ID].updated).Equal(period) {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-slots }()
			fresh[i], _ = fetchCalendar(ctx, src.URL)
		}()
	}
	wg.Wait()
	merged := []appointment{}
	missing := 0
	available := false
	for i, src := range sources {
		if fresh[i] != nil {
			updated := time.Now()
			c.cache[src.ID] = calendarCache{fresh[i].calendar, updated}
			saveICalFeed(c.file, src.URL, fresh[i].data, updated)
		}
		cached := c.cache[src.ID]
		if cached.feed == nil {
			missing++
			continue
		}
		available = true
		if fresh[i] == nil && (force || !calendarCachePeriod(cached.updated).Equal(period)) {
			missing++
		}
		for _, event := range calendarAppointments(cached.feed, from, to) {
			event.Calendar = src.Name
			if event.Color == "" {
				event.Color = src.Color
			}
			merged = append(merged, event)
		}
	}
	if !available {
		http.Error(w, "Calendar unavailable. Retrying shortly.", 502)
		return
	}
	if force && missing > 0 {
		http.Error(w, "Some calendars could not refresh. Try again.", 502)
		return
	}
	if missing > 0 {
		w.Header().Set("X-Calendar-Stale", strconv.Itoa(missing))
	}
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].Start.Before(merged[j].Start) })
	reply(w, 200, merged)
}

type downloadedCalendar struct {
	calendar *ical.Calendar
	data     []byte
}

func fetchCalendar(ctx context.Context, link string) (*downloadedCalendar, error) {
	client := http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, "GET", link, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	const maxFeed = 16 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFeed+1))
	if resp.StatusCode != 200 || err != nil || len(data) > maxFeed {
		return nil, errors.New("invalid calendar response")
	}
	calendar, err := ical.NewDecoder(bytes.NewReader(data)).Decode()
	if err != nil {
		return nil, err
	}
	return &downloadedCalendar{calendar, data}, nil
}

func calendarAppointments(cal *ical.Calendar, from, to time.Time) []appointment {
	events := cal.Events()
	type instance struct {
		uid string
		at  int64
	}
	overrides := map[instance]bool{}
	for _, event := range events {
		if id := event.Props.Get("RECURRENCE-ID"); id != nil {
			uid, _ := event.Props.Text("UID")
			at, _ := id.DateTime(time.Local)
			overrides[instance{uid, at.Unix()}] = true
		}
	}
	items := []appointment{}
	for _, event := range events {
		if status, _ := event.Status(); status == ical.EventCancelled {
			continue
		}
		start, err := event.DateTimeStart(time.Local)
		if err != nil || start.IsZero() {
			continue
		}
		end, err := event.DateTimeEnd(time.Local)
		if err != nil || end.Before(start) {
			continue
		}
		allDay := event.Props.Get("DTSTART").ValueType() == ical.ValueDate
		title, _ := event.Props.Text("SUMMARY")
		if title == "" {
			title = "Busy"
		}
		location, _ := event.Props.Text("LOCATION")
		description, _ := event.Props.Text("DESCRIPTION")
		uid, _ := event.Props.Text("UID")
		color, _ := event.Props.Text("COLOR")
		if !calendarColor.MatchString(color) {
			color = ""
		}
		duration := end.Sub(start)
		if duration == 0 {
			duration = time.Minute
		}
		times := []time.Time{start}
		if rule := event.Props.Get("RRULE"); rule != nil {
			if strings.Contains(rule.Value, "SECONDLY") || strings.Contains(rule.Value, "MINUTELY") {
				continue
			}
			set, err := event.RecurrenceSet(time.Local)
			if err != nil || set == nil {
				continue
			}
			times = set.Between(from.Add(-duration), to, true)
		}
		for _, at := range times {
			until := at.Add(duration)
			if !at.Before(to) || !until.After(from) || event.Props.Get("RECURRENCE-ID") == nil && overrides[instance{uid, at.Unix()}] {
				continue
			}
			items = append(items, appointment{Title: title, Location: location, Description: description, Start: at, End: until, AllDay: allDay, Color: color})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Start.Before(items[j].Start) })
	return items
}
