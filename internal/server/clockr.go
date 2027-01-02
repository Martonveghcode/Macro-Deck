package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"macrodeck/internal/config"
)

const clockrURL = "http://127.0.0.1:8765/api"

var clockrClient = &http.Client{
	Timeout:       4 * time.Second,
	Transport:     &http.Transport{},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type clockrProject struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Archived any    `json:"archived"`
}
type clockrTracker struct {
	Running *struct {
		ID        int64
		ProjectID int64  `json:"project_id"`
		Paused    string `json:"paused_utc"`
		Pending   string `json:"pending_stop_utc"`
		End       string `json:"end_utc"`
	}
	State struct {
		Projects []clockrProject
		Auto     int64 `json:"active_auto_entry"`
		Queue    []struct {
			Entry int64 `json:"entry_id"`
		} `json:"work_queue"`
	}
}

func clockrRequest(ctx context.Context, base, method, path string, payload map[string]int64, result any) error {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, body)
	if err != nil {
		return err
	}
	if payload != nil {
		req.Header.Set("X-Clockify-Local", "1")
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := clockrClient.Do(req)
	if err != nil {
		return errors.New("Check ClockR on port 8765")
	}
	defer res.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(res.Body, 16<<20))
	if res.StatusCode != 200 {
		var problem struct{ Error string }
		if decoder.Decode(&problem) == nil && problem.Error != "" {
			return errors.New(problem.Error)
		}
		return fmt.Errorf("ClockR returned %d", res.StatusCode)
	}
	if result == nil {
		result = &struct{}{}
	}
	if decoder.Decode(result) != nil {
		return errors.New("Invalid ClockR response")
	}
	return nil
}

func clockrProjects(w http.ResponseWriter, r *http.Request) {
	var tracker clockrTracker
	if err := clockrRequest(r.Context(), clockrURL, "GET", "/tracker", nil, &tracker); err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	projects := []clockrProject{}
	for _, p := range tracker.State.Projects {
		if p.Archived != true && p.Archived != float64(1) {
			projects = append(projects, p)
		}
	}
	reply(w, 200, projects)
}

func (e *Editor) clockrAction(w http.ResponseWriter, r *http.Request) {
	tab, err := strconv.Atoi(r.PathValue("tab"))
	e.mu.Lock()
	d, live := e.deck.Display, e.deck.Live
	if err != nil || tab < 0 || tab > len(e.deck.Tabs) {
		d = nil
	} else if tab > 0 {
		d = e.deck.Tabs[tab-1].Display
	}
	var button config.Widget
	if d != nil {
		for _, v := range d.Widgets {
			if v.Kind == "clockr" && !v.Hidden && v.ID == r.PathValue("id") && v.TimerAction == r.PathValue("action") {
				button = v
				break
			}
		}
	}
	e.mu.Unlock()
	if button.ID == "" {
		http.Error(w, "Save the ClockR button first", 404)
		return
	}
	if !live || e.dev {
		http.Error(w, "Dry run", 403)
		return
	}
	if !e.clockrMu.TryLock() {
		http.Error(w, "ClockR busy", 429)
		return
	}
	defer e.clockrMu.Unlock()
	result, err := runClockr(r.Context(), clockrURL, button, r.PathValue("confirm"))
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	reply(w, 200, result)
}

type clockrResult struct {
	Message string `json:"message"`
	Confirm string `json:"confirm,omitempty"`
}

func runClockr(ctx context.Context, base string, b config.Widget, confirm string) (clockrResult, error) {
	var tracker clockrTracker
	var result clockrResult
	if err := clockrRequest(ctx, base, "GET", "/tracker", nil, &tracker); err != nil {
		return result, err
	}
	t := tracker.Running
	payload := map[string]int64{}
	action := b.TimerAction
	if t == nil {
		if action != "start" {
			return result, errors.New("No active timer")
		}
		if b.ProjectID > 0 {
			payload["project_id"] = b.ProjectID
		}
		result.Message = "Started"
	} else {
		if t.ID <= 0 || t.End != "" {
			return result, errors.New("Invalid active timer")
		}
		payload["id"] = t.ID
		switch action {
		case "start":
			if t.Pending != "" {
				return result, errors.New("Save in ClockR")
			}
			if t.Paused == "" {
				return result, errors.New("Already running")
			}
			action = "resume"
			result.Message = "Resumed"
		case "pause":
			if t.Paused != "" {
				return result, errors.New("Already paused")
			}
			result.Message = "Paused"
		case "stop":
			if tracker.State.Auto == t.ID {
				action = "auto-tracking/stop"
			} else {
				for _, block := range tracker.State.Queue {
					if block.Entry == t.ID {
						action = "work-queue/stop"
						break
					}
				}
			}
			if action == "stop" {
				if t.ProjectID == 0 && b.ProjectID > 0 {
					payload["project_id"] = b.ProjectID
				}
				result.Message = "Save on PC"
				return result, clockrRequest(ctx, base, "POST", "/window/save-time/open", payload, nil)
			}
			result.Message = "Stopped"
		case "delete":
			id := strconv.FormatInt(t.ID, 10)
			if confirm == "0" {
				return clockrResult{"Tap to delete", id}, nil
			}
			if confirm != id {
				return result, errors.New("Timer changed")
			}
			result.Message = "Deleted"
			return result, clockrRequest(ctx, base, "DELETE", "/entries/"+id, map[string]int64{}, nil)
		default:
			return result, errors.New("Invalid action")
		}
	}
	path := "/timer/" + action
	if action == "auto-tracking/stop" || action == "work-queue/stop" {
		path = "/" + action
	}
	return result, clockrRequest(ctx, base, "POST", path, payload, nil)
}
