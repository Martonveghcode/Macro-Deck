package server

import (
	"bytes"
	"context"
	ical "github.com/emersion/go-ical"
	"macrodeck/internal/config"
	"net/http/httptest"
	"os"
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
