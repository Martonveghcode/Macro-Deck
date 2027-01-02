package server

import (
	"context"
	"io"
	"macrodeck/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClockrButtons(t *testing.T) {
	const active = `{"running":{"id":42,"project_id":5}}`
	for _, tc := range []struct {
		action, tracker, confirm, write, message string
	}{
		{"start", `{"running":null}`, "0", `POST /timer/start {"project_id":7}`, "Started"},
		{"start", `{"running":{"id":42,"paused_utc":"2026-01-01"}}`, "0", `POST /timer/resume {"id":42}`, "Resumed"},
		{"start", active, "0", "", "Already running"},
		{"pause", active, "0", `POST /timer/pause {"id":42}`, "Paused"},
		{"stop", active, "0", `POST /window/save-time/open {"id":42}`, "Save on PC"},
		{"stop", `{"running":{"id":42}}`, "0", `POST /window/save-time/open {"id":42,"project_id":7}`, "Save on PC"},
		{"stop", `{"running":{"id":42},"state":{"active_auto_entry":42}}`, "0", `POST /auto-tracking/stop {"id":42}`, "Stopped"},
		{"stop", `{"running":{"id":42},"state":{"work_queue":[{"entry_id":42}]}}`, "0", `POST /work-queue/stop {"id":42}`, "Stopped"},
		{"delete", active, "0", "", "Tap to delete"},
		{"delete", active, "41", "", "Timer changed"},
		{"delete", `{"running":null}`, "42", "", "No active timer"},
		{"delete", active, "42", "DELETE /entries/42 {}", "Deleted"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			var write string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" && r.URL.Path == "/tracker" {
					io.WriteString(w, tc.tracker)
					return
				}
				if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-Clockify-Local") != "1" {
					t.Error("missing ClockR headers")
				}
				body, _ := io.ReadAll(r.Body)
				write += r.Method + " " + r.URL.Path + " " + string(body)
				io.WriteString(w, `{"ok":true}`)
			}))
			result, err := runClockr(context.Background(), srv.URL, config.Widget{TimerAction: tc.action, ProjectID: 7}, tc.confirm)
			srv.Close()
			if err != nil {
				result.Message = err.Error()
			}
			if write != tc.write || result.Message != tc.message {
				t.Fatalf("write %q, result %+v", write, result)
			}
			if tc.message == "Tap to delete" && result.Confirm != "42" {
				t.Fatal("missing confirmation")
			}
		})
	}
}
