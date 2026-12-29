package server

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	ical "github.com/emersion/go-ical"
	"macrodeck/internal/config"
	"macrodeck/internal/secret"
)

type appointment struct {
	Title       string    `json:"title"`
	Location    string    `json:"location,omitempty"`
	Description string    `json:"description,omitempty"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	AllDay      bool      `json:"allDay"`
}
type calendarFeed struct {
	mu      sync.Mutex
	file    string
	feed    *ical.Calendar
	updated time.Time
}

func googleFeed(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "calendar.google.com" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && strings.HasPrefix(u.Path, "/calendar/ical/") && strings.HasSuffix(u.Path, "/basic.ics") && !strings.Contains(u.Path, "..")
}

func (c *calendarFeed) status(w http.ResponseWriter, r *http.Request) {
	_, err := os.Stat(c.file)
	reply(w, 200, map[string]bool{"connected": err == nil})
}

const calendarPurpose = "MacroDeck Google Calendar"

func savedCalendarURL(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	raw, err := secret.Protect(data, calendarPurpose, false)
	defer clear(raw)
	if err != nil || !googleFeed(string(raw)) {
		return "", errors.New("invalid calendar connection")
	}
	return string(raw), nil
}

func (c *calendarFeed) configure(w http.ResponseWriter, r *http.Request) {
	var body struct {
		URL        string
		Disconnect bool
	}
	if !readJSON(w, r, 4096, &body) {
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(20 * time.Second))
	c.mu.Lock()
	defer c.mu.Unlock()
	oldURL, _ := savedCalendarURL(c.file)
	if body.Disconnect {
		if err := os.Remove(c.file); err != nil && !os.IsNotExist(err) {
			http.Error(w, "Could not disconnect", 500)
			return
		}
		c.feed = nil
		c.updated = time.Time{}
		if oldURL != "" {
			_ = os.Remove(icalCachePath(c.file, oldURL))
		}
	} else {
		link := strings.TrimSpace(body.URL)
		if !googleFeed(link) {
			http.Error(w, "Use the Google Calendar iCal address ending in basic.ics", 400)
			return
		}
		feed, err := fetchCalendar(r.Context(), link)
		if err != nil {
			http.Error(w, "Could not read that Google calendar. Check the iCal address.", 400)
			return
		}
		protected, err := secret.Protect([]byte(link), calendarPurpose, true)
		if err != nil || config.Replace(c.file, protected) != nil {
			http.Error(w, "Could not save this connection.", 500)
			return
		}
		c.feed = feed.calendar
		c.updated = time.Now()
		if oldURL != "" && oldURL != link {
			_ = os.Remove(icalCachePath(c.file, oldURL))
		}
		saveICalFeed(c.file, link, feed.data, c.updated)
	}
	w.WriteHeader(204)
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
	if force || c.feed == nil || !calendarCachePeriod(c.updated).Equal(calendarCachePeriod(now)) {
		link, err := savedCalendarURL(c.file)
		if os.IsNotExist(err) {
			http.Error(w, "Connect Google Calendar in Widgets.", 409)
			return
		}
		if err != nil {
			http.Error(w, "Reconnect Google Calendar.", 409)
			return
		}
		if c.feed == nil {
			c.feed, c.updated = loadICalFeed(c.file, link)
		}
		if force || c.feed == nil || !calendarCachePeriod(c.updated).Equal(calendarCachePeriod(now)) {
			feed, err := fetchCalendar(r.Context(), link)
			if err != nil {
				http.Error(w, "Calendar unavailable. Retrying shortly.", 502)
				return
			}
			c.feed = feed.calendar
			c.updated = time.Now()
			saveICalFeed(c.file, link, feed.data, c.updated)
		}
	}
	reply(w, 200, calendarAppointments(c.feed, from, to))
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
			items = append(items, appointment{Title: title, Location: location, Description: description, Start: at, End: until, AllDay: allDay})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Start.Before(items[j].Start) })
	return items
}
