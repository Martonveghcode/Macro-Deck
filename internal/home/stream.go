package home

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/gorilla/websocket"
	"log/slog"

	"slices"
	"strings"
	"time"
)

var rejected = errors.New("authentication failed")

type frame struct {
	Type    string          `json:"type"`
	ID      int             `json:"id"`
	Success bool            `json:"success"`
	Result  json.RawMessage `json:"result"`
	Event   struct {
		Data struct {
			ID  string  `json:"entity_id"`
			New *entity `json:"new_state"`
		} `json:"data"`
	} `json:"event"`
}

func (c *Client) watch(ctx context.Context, token string) {
	delay := time.Second
	for ctx.Err() == nil {
		if c.View().Status != "connected" {
			c.set(View{Status: "connecting"})
		}
		err := c.session(ctx, token)
		if ctx.Err() != nil {
			return
		}
		slog.Debug("Home Assistant subscription ended", "error", err)
		if errors.Is(err, rejected) {
			c.set(View{Status: "unauthorized"})
			return
		}
		v := c.View()
		if v.Status == "connected" {
			delay = time.Second
		}
		c.set(View{Status: "offline", Devices: v.Devices})
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(60*time.Second, 2*delay)
	}
}
func (c *Client) session(ctx context.Context, token string) error {
	token, err := c.accessToken(ctx, token)
	if err != nil {
		return err
	}
	dial := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	ws, resp, err := dial.DialContext(ctx, "ws"+strings.TrimPrefix(c.base, "http")+"/api/websocket", nil)
	if err != nil {
		if resp != nil {
			resp.Body.Close()
		}
		return err
	}
	defer ws.Close()
	stop := context.AfterFunc(ctx, func() { ws.Close() })
	defer stop()
	ws.SetReadLimit(24 << 20)
	ws.SetReadDeadline(time.Now().Add(10 * time.Second))
	send := func(value any) error {
		ws.SetWriteDeadline(time.Now().Add(5 * time.Second))
		return ws.WriteJSON(value)
	}
	var devices []Device
	for {
		var f frame
		if err = ws.ReadJSON(&f); err != nil {
			return err
		}
		switch f.Type {
		case "auth_required":
			err = send(map[string]any{"type": "auth", "access_token": token})
		case "auth_invalid":
			return rejected
		case "auth_ok":
			err = send(map[string]any{"id": 1, "type": "subscribe_events", "event_type": "state_changed"})
		case "result":
			if !f.Success {
				return rejected
			}
			if f.ID == 1 {
				err = send(map[string]any{"id": 2, "type": "get_states"})
			}
			if f.ID == 2 {
				var all []entity
				if err = json.Unmarshal(f.Result, &all); err != nil {
					return err
				}
				devices = c.project(all)
				ws.SetReadDeadline(time.Time{})
				c.set(View{"connected", devices})
			}
		case "event":
			data := f.Event.Data
			if devices == nil || !c.allowed(data.ID) {
				continue
			}
			next := slices.Clone(devices)
			i := slices.IndexFunc(next, func(d Device) bool { return d.ID == data.ID })
			if data.New == nil {
				if i >= 0 {
					next = slices.Delete(next, i, i+1)
				}
			} else if data.New.ID == data.ID {
				if i >= 0 {
					next[i] = c.device(*data.New)
				} else {
					next = append(next, c.device(*data.New))
					sortDevices(next)
				}
			}
			devices = next
			c.set(View{"connected", devices})
		}
		if err != nil {
			return err
		}
	}
}
