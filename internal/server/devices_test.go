package server

import (
	"bytes"
	"context"
	"encoding/json"
	ical "github.com/emersion/go-ical"
	"macrodeck/internal/config"
	"macrodeck/internal/secret"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCalendarFeed(t *testing.T) {
	if !googleFeed("https://calendar.google.com/calendar/ical/example/private-123/basic.ics") || googleFeed("https://calendar.google.com.other.org/calendar/ical/id/public/basic.ics") {
		t.Fatal("feed restriction")
	}
	data := []byte(`BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:abc
DTSTART;TZID=Europe/Madrid:20261004T110000
DTEND;TZID=Europe/Madrid:20261004T120000
RRULE:FREQ=DAILY;COUNT=4
EXDATE;TZID=Europe/Madrid:20261005T110000
SUMMARY:Meeting
END:VEVENT
BEGIN:VEVENT
UID:abc
RECURRENCE-ID;TZID=Europe/Madrid:20261006T110000
DTSTART;TZID=Europe/Madrid:20261006T140000
SUMMARY:Moved
DESCRIPTION:Read https://example.com/agenda
END:VEVENT
BEGIN:VEVENT
UID:day
DTSTART;VALUE=DATE:20261010
SUMMARY:Holiday
END:VEVENT
END:VCALENDAR
`)
	feed, err := ical.NewDecoder(bytes.NewReader(data)).Decode()
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	items := calendarAppointments(feed, from.AddDate(0, 0, -8), from.AddDate(0, 0, 9))
	if len(items) != 4 || items[1].Title != "Moved" || !items[3].AllDay {
		t.Fatal(items)
	}
	request := httptest.NewRequest("GET", "/api/device/calendar?from=2026-10-06T00:00:00Z&to=2026-10-08T00:00:00Z", nil)
	start, end, err := calendarWindow(request, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	items = calendarAppointments(feed, start, end)
	if len(items) != 2 || items[0].Title != "Moved" || items[1].Title != "Meeting" {
		t.Fatal(items)
	}

	const link = "https://calendar.google.com/calendar/ical/example/private-cache-test/basic.ics"
	path := filepath.Join(t.TempDir(), "calendar.dpapi")
	protected, err := secret.Protect([]byte(link), calendarPurpose, true)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, protected, 0600); err != nil {
		t.Fatal(err)
	}
	// The feed cache can hold data larger than the credential storage limit.
	extra := bytes.Repeat([]byte("X-TEST:abcdefghijklmnopqrstuvwxyz\n"), 1200)
	largeFeed := bytes.Replace(data, []byte("BEGIN:VEVENT"), append(extra, []byte("BEGIN:VEVENT")...), 1)
	saveICalFeed(path, link, largeFeed, time.Now())
	reopened := calendarFeed{file: path}
	response := httptest.NewRecorder()
	reopened.read(response, request)
	var restored []appointment
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &restored) != nil ||
		len(restored) != 2 || restored[0].Title != "Moved" || restored[0].Description != "Read https://example.com/agenda" || restored[1].Title != "Meeting" {
		t.Fatal("calendar did not restore its saved feed", response.Code, response.Body.String())
	}
}
func TestCalendarDefaultWindowReusesLocalDay(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/device/calendar", nil)
	morning := time.Date(2026, 11, 1, 0, 1, 0, 0, time.Local)
	evening := time.Date(2026, 11, 1, 23, 59, 0, 0, time.Local)
	from, to, err := calendarWindow(request, morning)
	if err != nil {
		t.Fatal(err)
	}
	sameFrom, sameTo, err := calendarWindow(request, evening)
	if err != nil || !sameFrom.Equal(from) || !sameTo.Equal(to) {
		t.Fatal("calendar window changed within one day", sameFrom, sameTo, err)
	}
	nextFrom, nextTo, err := calendarWindow(request, evening.AddDate(0, 0, 1))
	if err != nil || !nextFrom.Equal(from.AddDate(0, 0, 1)) || !nextTo.Equal(to.AddDate(0, 0, 1)) {
		t.Fatal("calendar window did not move to the next day", nextFrom, nextTo, err)
	}
}

func TestCalendarCacheRefreshAtFive(t *testing.T) {
	midnight := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	evening := time.Date(2026, 11, 1, 17, 0, 0, 0, time.Local)
	if before := calendarCachePeriod(evening.Add(-time.Second)); !before.Equal(midnight) {
		t.Fatal("morning cache expired before 5 PM", before)
	}
	for _, now := range []time.Time{evening, evening.Add(time.Hour).UTC()} {
		if period := calendarCachePeriod(now); !period.Equal(evening) {
			t.Fatal("evening cache did not begin at 5 PM local time", period)
		}
	}
	tomorrow := midnight.AddDate(0, 0, 1)
	if period := calendarCachePeriod(tomorrow); !period.Equal(tomorrow) {
		t.Fatal("evening cache did not expire at midnight", period)
	}
}

func TestCalendarWeekRouting(t *testing.T) {
	s := &Server{host: "127.0.0.1:8768", key: "test-key"}
	e := &Editor{}
	e.calendar.file = filepath.Join(t.TempDir(), "disconnected.dpapi")
	mux := http.NewServeMux()
	e.deviceRoutes(mux, false)
	handler := s.guard(mux)
	const week = "from=2026-10-25T00%3A00%3A00Z&to=2026-11-01T01%3A00%3A00Z"
	for _, tc := range []struct {
		method, path, key string
		want              int
	}{
		{"GET", "/api/device/calendar?" + week, s.key, 409},
		{"GET", "/api/device/calendar?" + week, "", 401},
		{"GET", "/api/device/calendar?from=2026-10-25T00:00:00Z", s.key, 400},
		{"GET", "/api/device/calendar?" + week + "&from=2026-10-25T00:00:00Z", s.key, 400},
		{"GET", "/api/device/calendar?" + week + "&other=value", s.key, 400},
		{"GET", "/api/device/system?" + week, s.key, 400},
		{"GET", "/api/device/%63alendar?" + week, s.key, 400},
		{"POST", "/api/device/calendar?" + week, s.key, 409},
		{"POST", "/api/device/calendar?" + week + "&other=value", s.key, 400},
	} {
		r := httptest.NewRequest(tc.method, "http://"+s.host+tc.path, nil)
		if tc.key != "" {
			r.Header.Set("Authorization", "Bearer "+tc.key)
		}
		if tc.method == "POST" {
			r.Header.Set("Origin", "http://"+s.host)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}

func TestAudioGuard(t *testing.T) {
	e := &Editor{deck: config.Deck{Display: &config.Display{Widgets: []config.Widget{{Kind: "mic"}}}}}
	for _, tc := range []struct {
		k, value string
		want     int
	}{{"mic", "1", 403}, {"mic", "2", 400}, {"volume", "50", 404}, {"volume", "120", 400}} {
		r := httptest.NewRequest("POST", "/", nil)
		r.SetPathValue("kind", tc.k)
		r.SetPathValue("value", tc.value)
		w := httptest.NewRecorder()
		e.setAudio(w, r)
		if w.Code != tc.want {
			t.Fatal(tc, w.Code)
		}
	}
}
func TestLocalUsage(t *testing.T) {
	if os.Getenv("DECK_TEST_USAGE") != "1" {
		t.Skip("requires signed in desktop CLI")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	limits := quota(ctx)
	t.Log("Codex detected", codexOpen(), "quota", limits.Primary != nil, "weekly", limits.Secondary != nil, "recent thread total", latestTokens() > 0)
	if limits.Primary == nil {
		t.Fatal("no usage")
	}
}

func TestCalendarMergeAndLegacyConnection(t *testing.T) {
	const link = "https://calendar.google.com/calendar/ical/example/private-123/basic.ics"
	c := calendarFeed{file: filepath.Join(t.TempDir(), "calendar.dpapi")}
	raw, err := secret.Protect([]byte(link), calendarPurpose, true)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(c.file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	sources, err := c.sources()
	if err != nil || len(sources) != 1 || sources[0].URL != link {
		t.Fatal("old connection not recognized", err)
	}
	sources = append(sources, calendarSource{"tests", "Tests", "#00bb00", strings.Replace(link, "example", "tests", 1)})
	if err = c.save(sources); err != nil {
		t.Fatal(err)
	}
	change := func(body string) {
		w := httptest.NewRecorder()
		c.configure(w, httptest.NewRequest("PUT", "/api/calendar", strings.NewReader(body)))
		if w.Code != 204 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	change(`{"id":"original","name":"Classes","color":"#f70000"}`)
	w := httptest.NewRecorder()
	c.status(w, nil)
	if strings.Contains(w.Body.String(), "private-") || !strings.Contains(w.Body.String(), "Tests") {
		t.Fatal("invalid public status")
	}
	now := time.Now()
	cached := func(title string, start time.Time) calendarCache {
		const stamp = "20060102T150405Z"
		data := "BEGIN:VCALENDAR\nVERSION:2.0\nBEGIN:VEVENT\nUID:fixture\nSUMMARY:" + title +
			"\nDTSTART:" + start.UTC().Format(stamp) + "\nDTEND:" + start.Add(time.Hour).UTC().Format(stamp) +
			"\nEND:VEVENT\nEND:VCALENDAR\n"
		feed, err := ical.NewDecoder(strings.NewReader(data)).Decode()
		if err != nil {
			t.Fatal(err)
		}
		return calendarCache{feed, now}
	}
	c.cache = map[string]calendarCache{
		"original": cached("Physics", now.Add(time.Hour)),
		"tests":    cached("Exam", now),
	}
	w = httptest.NewRecorder()
	c.read(w, httptest.NewRequest("GET", "/api/device/calendar", nil))
	var entries []appointment
	if json.Unmarshal(w.Body.Bytes(), &entries) != nil || len(entries) != 2 || entries[0].Color != "#00bb00" || entries[1].Calendar != "Classes" || entries[1].Color != "#f70000" {
		t.Fatal(w.Body.String())
	}
	change(`{"id":"tests","disconnect":true}`)
	sources, err = c.sources()
	if err != nil || len(sources) != 1 || sources[0].URL != link {
		t.Fatal("disconnect affected another calendar")
	}
}
