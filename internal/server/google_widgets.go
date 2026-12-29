package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"sync"
	"time"

	"macrodeck/internal/config"
)

type googleDate struct{ Date, DateTime string }

func (d googleDate) value() (time.Time, error) {
	if d.Date != "" {
		return time.ParseInLocation(time.DateOnly, d.Date, time.Local)
	}
	return time.Parse(time.RFC3339, d.DateTime)
}

type googleEvent struct {
	Summary, Location, Description, ColorID, Status string
	Start, End                                      googleDate
}
type googleCalendar struct {
	ID, Summary, SummaryOverride, BackgroundColor, ColorID string
	Selected, Hidden                                       bool
}
type paletteColor struct{ Background string }

type googleAgendaWindow struct {
	From, To time.Time
	Items    []appointment
}

type savedGoogleAgenda struct {
	Connection string
	Period     time.Time
	Windows    []googleAgendaWindow
}

const agendaCachePurpose = "MacroDeck Google Calendar agenda cache v2"
const maxAgendaWindows = 24

func (g *googleService) agendaCachePath() string {
	return g.file + ".agenda-cache.dpapi"
}

// Called with g.mu held on disconnect or account change.
func (g *googleService) invalidateWidgets() {
	g.taskCache = nil
	g.calendarVersion++
	g.agendaCache = nil
	if g.file != "" {
		_ = os.Remove(g.agendaCachePath())
	}
}

func (g *googleService) agenda(ctx context.Context, now, from, to time.Time, force bool) ([]appointment, error) {
	// Serialize cache misses so multiple displays can share the same first fetch.
	g.agendaMu.Lock()
	defer g.agendaMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	g.mu.Lock()
	period := calendarCachePeriod(now)
	if !g.agendaPeriod.Equal(period) {
		g.agendaCache = nil
		if g.agendaPeriod.IsZero() && g.file != "" && g.grant != nil && g.grant.CalendarCacheID != "" {
			var saved savedGoogleAgenda
			if loadCalendarCache(g.agendaCachePath(), agendaCachePurpose, &saved) &&
				saved.Period.Equal(period) && saved.Connection == g.grant.CalendarCacheID && len(saved.Windows) <= maxAgendaWindows {
				g.agendaCache = saved.Windows
			}
		}
		g.agendaPeriod = period
	}
	if !force {
		for _, window := range g.agendaCache {
			if window.From.Equal(from) && window.To.Equal(to) {
				g.mu.Unlock()
				return window.Items, nil
			}
		}
	}
	version := g.calendarVersion
	g.mu.Unlock()

	items, err := g.fetchAgenda(ctx, from, to)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.calendarVersion != version {
		return nil, errors.New("Google Calendar connection changed. Try again.")
	}
	if force {
		g.agendaCache = nil
	}
	if len(g.agendaCache) == maxAgendaWindows {
		g.agendaCache = slices.Delete(g.agendaCache, 0, 1)
	}
	g.agendaCache = append(g.agendaCache, googleAgendaWindow{from, to, items})
	if g.file != "" && g.grant != nil && g.grant.CalendarCacheID != "" {
		saveCalendarCache(g.agendaCachePath(), agendaCachePurpose, savedGoogleAgenda{g.grant.CalendarCacheID, period, g.agendaCache})
	}
	return items, nil
}

func (g *googleService) fetchAgenda(ctx context.Context, from, to time.Time) ([]appointment, error) {
	calendars, err := googlePages[googleCalendar](ctx, g, calendarAPI+"/users/me/calendarList", nil)
	if err != nil {
		return nil, err
	}
	var palette struct{ Event, Calendar map[string]paletteColor }
	if err = g.request(ctx, calendarAPI+"/colors", "", &palette); err != nil {
		return nil, err
	}
	items := []appointment{}
	for _, cal := range calendars {
		if cal.Hidden || !cal.Selected {
			continue
		}
		name := cal.SummaryOverride
		if name == "" {
			name = cal.Summary
		}
		base := cal.BackgroundColor
		if !calendarColor.MatchString(base) {
			base = palette.Calendar[cal.ColorID].Background
		}
		if !calendarColor.MatchString(base) {
			base = "#4285f4"
		}
		events, err := googlePages[googleEvent](ctx, g, calendarAPI+"/calendars/"+url.PathEscape(cal.ID)+"/events", url.Values{
			"singleEvents": {"true"}, "maxResults": {"2500"}, "timeMin": {from.Format(time.RFC3339)}, "timeMax": {to.Format(time.RFC3339)},
			"fields": {"nextPageToken,items(summary,location,description,status,start,end,colorId)"},
		})
		if err != nil {
			return nil, err
		}
		for _, event := range events {
			start, a := event.Start.value()
			end, b := event.End.value()
			if event.Status == "cancelled" || a != nil || b != nil || !end.After(start) {
				continue
			}
			color := palette.Event[event.ColorID].Background
			if !calendarColor.MatchString(color) {
				color = base
			}
			if event.Summary == "" {
				event.Summary = "Busy"
			}
			items = append(items, appointment{Title: event.Summary, Calendar: name, Location: event.Location, Description: event.Description, Start: start, End: end, Color: color, AllDay: event.Start.Date != ""})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Start.Before(items[j].Start) })
	return items, nil
}

type googleList struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}
type googleTask struct {
	googleList
	Due     string `json:"due,omitempty"`
	Status  string `json:"status,omitempty"`
	Hidden  bool   `json:"hidden,omitempty"`
	Deleted bool   `json:"deleted,omitempty"`
}

func googleContext(w http.ResponseWriter, r *http.Request) (context.Context, context.CancelFunc) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(22 * time.Second))
	return context.WithTimeout(r.Context(), 20*time.Second)
}
func (e *Editor) taskLists(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := googleContext(w, r)
	defer cancel()
	lists, err := googlePages[googleList](ctx, &e.google, tasksAPI+"/users/@me/lists", nil)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	reply(w, 200, lists)
}

// Paired displays may only see and complete tasks in saved visible lists.
func (e *Editor) allowedList(id string) (bool, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	has := func(d *config.Display) bool {
		if d == nil {
			return false
		}
		for _, widget := range d.Widgets {
			if widget.Kind == "tasks" && !widget.Hidden && slices.Contains(widget.TaskLists, id) {
				return true
			}
		}
		return false
	}
	live := e.deck.Live && !e.dev
	if has(e.deck.Display) {
		return true, live
	}
	for _, tab := range e.deck.Tabs {
		if has(tab.Display) {
			return true, live
		}
	}
	return false, live
}
func (e *Editor) taskRoute(remote bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, id := r.PathValue("list"), r.PathValue("task")
		allowed, live := e.allowedList(list)
		if !config.ValidTaskID(list) || (remote || id != "") && !allowed {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := googleContext(w, r)
		defer cancel()
		endpoint := tasksAPI + "/lists/" + list + "/tasks"
		if id != "" {
			if !live {
				http.Error(w, "Dry run", 403)
				return
			}
			if !config.ValidTaskID(id) {
				http.NotFound(w, r)
				return
			}
			if err := e.google.request(ctx, endpoint+"/"+id, `{"status":"completed"}`, nil); err != nil {
				http.Error(w, err.Error(), 502)
				return
			}
			e.google.mu.Lock()
			delete(e.google.taskCache, list)
			e.google.mu.Unlock()
			w.WriteHeader(204)
			return
		}
		data, err := e.google.readTasks(ctx, list)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		reply(w, 200, data)
	}
}

type taskGroup struct {
	Title string       `json:"title"`
	Tasks []googleTask `json:"tasks"`
}
type taskEntry struct {
	mu               sync.Mutex
	data             taskGroup
	titleAt, itemsAt time.Time
}

// Coalesce reads per list without blocking other lists or Google sign-in.
// This cache is memory-only. Items expire before the next widget refresh.
func (g *googleService) readTasks(ctx context.Context, list string) (taskGroup, error) {
	g.mu.Lock()
	entry := g.taskCache[list]
	if entry == nil {
		if g.taskCache == nil {
			g.taskCache = make(map[string]*taskEntry)
		}
		if len(g.taskCache) >= 64 {
			for key := range g.taskCache {
				delete(g.taskCache, key)
				break
			}
		}
		entry = &taskEntry{}
		g.taskCache[list] = entry
	}
	g.mu.Unlock()

	entry.mu.Lock()
	defer entry.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return taskGroup{}, err
	}
	if time.Since(entry.titleAt) >= 10*time.Minute {
		var meta googleList
		if err := g.request(ctx, tasksAPI+"/users/@me/lists/"+list, "", &meta); err != nil {
			return taskGroup{}, err
		}
		entry.data.Title = meta.Title
		entry.titleAt = time.Now()
	}
	if time.Since(entry.itemsAt) >= 45*time.Second {
		tasks, err := googlePages[googleTask](ctx, g, tasksAPI+"/lists/"+list+"/tasks", url.Values{"showCompleted": {"false"}, "showHidden": {"false"}, "maxResults": {"100"}, "fields": {"nextPageToken,items(id,title,due,status,hidden,deleted)"}})
		if err != nil {
			return taskGroup{}, err
		}
		entry.data.Tasks = slices.DeleteFunc(tasks, func(t googleTask) bool {
			return t.Hidden || t.Deleted || t.Status == "completed" || !config.ValidTaskID(t.ID)
		})
		entry.itemsAt = time.Now()
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.taskCache[list] != entry {
		return taskGroup{}, errors.New("Google Tasks changed. Refresh the list.")
	}
	return entry.data, nil
}
