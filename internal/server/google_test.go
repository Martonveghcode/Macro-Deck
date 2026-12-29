package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
	"macrodeck/internal/config"
)

type googleTransport func(*http.Request) string

func (f googleTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(f(r))), Header: make(http.Header)}, nil
}

func TestGoogleWidgets(t *testing.T) {
	e := &Editor{deck: config.Deck{Display: &config.Display{Widgets: []config.Widget{{Kind: "tasks", TaskLists: []string{"demo"}}}}}}
	e.deck.Display.Widgets = append(e.deck.Display.Widgets, config.Widget{Kind: "calendar"})
	completed, calendarFetches := 0, 0
	listReads, taskReads := 0, 0
	e.google.transport = googleTransport(func(r *http.Request) string {
		if r.Header.Get("Authorization") != "Bearer mock" {
			t.Error("missing access token")
		}
		switch r.URL.Path {
		case "/calendar/v3/users/me/calendarList":
			return `{"items":[{"id":"work","summary":"Work","backgroundColor":"#225588","selected":true},{"id":"skip","selected":false}]}`
		case "/calendar/v3/colors":
			return `{"event":{"7":{"background":"#ff2211"}}}`
		case "/calendar/v3/calendars/work/events":
			calendarFetches++
			query := r.URL.Query()
			if !strings.Contains(query.Get("fields"), "description") {
				t.Error("description missing from Google request")
			}
			if query.Get("singleEvents") != "true" {
				t.Error("recurrence expansion")
			}
			if query.Get("timeMin") != "2026-07-01T00:00:00Z" || query.Get("timeMax") != "2026-07-08T00:00:00Z" {
				t.Error("requested week did not reach Google Calendar")
			}
			return `{"items":[{"summary":"Today","description":"Meeting notes","colorId":"7","start":{"date":"2026-07-01"},"end":{"date":"2026-07-02"}},{"summary":"Later","start":{"dateTime":"2026-07-03T10:00:00Z"},"end":{"dateTime":"2026-07-03T11:00:00Z"}}]}`
		case "/tasks/v1/users/@me/lists/demo":
			listReads++
			return `{"id":"demo","title":"Work"}`
		case "/tasks/v1/lists/demo/tasks":
			taskReads++
			if r.URL.Query().Get("pageToken") == "next" {
				return `{"items":[{"id":"b","title":"Second"}]}`
			}
			return `{"items":[{"id":"a","title":"First"},{"id":"done","status":"completed"}],"nextPageToken":"next"}`
		case "/tasks/v1/lists/demo/tasks/a":
			data, _ := io.ReadAll(r.Body)
			if r.Method != "PATCH" || string(data) != `{"status":"completed"}` {
				t.Error("unexpected task change")
			}
			completed++
			return "{}"
		}
		t.Errorf("unknown API path %s", r.URL.Path)
		return "{}"
	})
	e.google.file = filepath.Join(t.TempDir(), "google.dpapi")
	if err := e.google.save(&googleGrant{Tasks: true, Calendar: true, CalendarCacheID: "test-account", Token: oauth2.Token{AccessToken: "mock"}}); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	e.deviceRoutes(mux, true)
	const week = "/api/device/calendar?from=2026-07-01T00:00:00Z&to=2026-07-08T00:00:00Z"
	for range 2 {
		calendar := httptest.NewRecorder()
		mux.ServeHTTP(calendar, httptest.NewRequest("GET", week, nil))
		var items []appointment
		if calendar.Code != 200 || json.Unmarshal(calendar.Body.Bytes(), &items) != nil || len(items) != 2 || items[0].Description != "Meeting notes" || items[0].Color != "#ff2211" || !items[0].AllDay || items[1].Color != "#225588" {
			t.Fatal(calendar.Code, calendar.Body.String())
		}
	}
	if calendarFetches != 1 {
		t.Fatal("same week fetched more than once", calendarFetches)
	}
	for _, method := range []string{"POST", "GET"} {
		calendar := httptest.NewRecorder()
		mux.ServeHTTP(calendar, httptest.NewRequest(method, week, nil))
		if calendar.Code != 200 || calendarFetches != 2 {
			t.Fatalf("%s did not refresh or reuse the refreshed cache: %d fetches, %s", method, calendarFetches, calendar.Body.String())
		}
	}
	tomorrow := calendarDay(time.Now()).AddDate(0, 0, 1)
	evening := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 17, 0, 0, 0, time.Local)
	from, to, err := calendarWindow(httptest.NewRequest("GET", week, nil), tomorrow)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		now     time.Time
		fetches int
	}{
		{tomorrow, 3},
		{evening.Add(-time.Second), 3},
		{evening, 4},
		{evening.Add(2 * time.Hour), 4},
		{tomorrow.AddDate(0, 0, 1), 5},
	} {
		reopened := googleService{file: e.google.file, transport: e.google.transport}
		reopened.load()
		if _, err := reopened.agenda(context.Background(), step.now, from, to, false); err != nil || calendarFetches != step.fetches {
			t.Fatalf("at %v got %d fetches, want %d: %v", step.now, calendarFetches, step.fetches, err)
		}
	}
	request := func(method, path string, want int) string {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, "/api/tasks/"+path, nil))
		if w.Code != want {
			t.Fatalf("%s returned %d, want %d", path, w.Code, want)
		}
		return w.Body.String()
	}
	request("GET", "other", 404)
	data := request("GET", "demo", 200)
	if !strings.Contains(data, "First") || !strings.Contains(data, "Second") || strings.Contains(data, "done") {
		t.Error(data)
	}
	for range 4 {
		request("GET", "demo", 200)
	}
	if listReads != 1 || taskReads != 2 {
		t.Fatalf("duplicate task requests: %d metadata, %d pages", listReads, taskReads)
	}
	e.google.taskCache["demo"].itemsAt = time.Now().Add(-time.Minute)
	request("GET", "demo", 200)
	if listReads != 1 || taskReads != 4 {
		t.Fatalf("expected only task pages on refresh: %d metadata, %d pages", listReads, taskReads)
	}
	request("POST", "demo/a", 403)
	e.deck.Live = true
	request("POST", "other/a", 404)
	request("POST", "demo/a", 204)
	request("GET", "demo", 200)
	if listReads != 2 || taskReads != 6 {
		t.Fatal("completion did not invalidate cache")
	}
	e.google.mu.Lock()
	e.google.grant = nil
	e.google.invalidateWidgets()
	e.google.mu.Unlock()
	request("GET", "demo", 502)
	e.deck.Display.Widgets[0].Hidden = true
	request("POST", "demo/a", 404)
	if completed != 1 {
		t.Fatal(completed)
	}
}

func TestGoogleConnect(t *testing.T) {
	g := &googleService{file: filepath.Join(t.TempDir(), "google.dpapi")}
	g.transport = googleTransport(func(r *http.Request) string {
		if r.URL.Host != "oauth2.googleapis.com" || r.FormValue("code_verifier") == "" {
			t.Error("bad token request")
		}
		return `{"access_token":"sample-access","refresh_token":"sample-refresh","token_type":"Bearer","expires_in":3600}`
	})
	w := httptest.NewRecorder()
	g.configure(w, httptest.NewRequest("PUT", "/api/google", strings.NewReader(`{"id":"client.apps.googleusercontent.com","secret":"mock-secret","tasks":true}`)))
	var result struct{ URL string }
	if json.Unmarshal(w.Body.Bytes(), &result) != nil {
		t.Fatal(w.Body.String())
	}
	u, err := url.Parse(result.URL)
	if err != nil || u.Query().Get("code_challenge_method") != "S256" || u.Query().Get("scope") != tasksScope || strings.Contains(result.URL, "mock-secret") {
		t.Fatal("invalid authorization URL")
	}
	callback := u.Query().Get("redirect_uri")
	res, err := http.Get(callback + "?state=invalid")
	if err != nil || res.StatusCode != 400 {
		t.Fatal("invalid state accepted", err)
	}
	res.Body.Close()
	res, err = http.Get(callback + "?state=" + u.Query().Get("state") + "&code=example")
	if err != nil || res.StatusCode != 200 {
		t.Fatal("exchange failed", err)
	}
	res.Body.Close()
	raw, err := os.ReadFile(g.file)
	if err != nil || strings.Contains(string(raw), "sample-") {
		t.Fatal("unprotected connection", err)
	}
	restored := &googleService{file: g.file}
	restored.load()
	if restored.grant == nil || !restored.grant.Tasks || restored.grant.Token.RefreshToken != "sample-refresh" {
		t.Fatal("could not restore credentials")
	}
}
