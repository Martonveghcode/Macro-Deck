package home

import (
	"encoding/json"
	"errors"
	"macrodeck/internal/config"
	"net/url"
	"os"
	"strings"
)

// Options are local to the Windows account and separate from any deck.
// Changing the origin invalidates the cryptographically bound credential.
type Options struct {
	Server   string                       `json:"server"`
	ClientID string                       `json:"clientId,omitempty"`
	Extra    []string                     `json:"extra,omitempty"`
	Fallback map[string]map[string]string `json:"fallback,omitempty"`
}

func LoadOptions(file string) (Options, error) {
	var opt Options
	data, err := os.ReadFile(file)
	if err == nil {
		if json.Unmarshal(data, &opt) != nil {
			return opt, errors.New("invalid Home Assistant connection file")
		}
	} else if !os.IsNotExist(err) {
		return opt, err
	}
	if v := os.Getenv("MACRODECK_HA_URL"); v != "" {
		opt.Server = v
	}
	if opt.Server == "" {
		opt.Server = "http://homeassistant.local:8123"
	}
	opt.Server = strings.TrimRight(opt.Server, "/")
	u, err := url.Parse(opt.Server)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return opt, errors.New("expected a Home Assistant HTTP(S) origin")
	}
	for id, ops := range opt.Fallback {
		if !strings.HasPrefix(id, "cover.") || !config.EntityID.MatchString(id) {
			return opt, errors.New("invalid cover fallback")
		}
		for op, scene := range ops {
			if (op != "open" && op != "close" && op != "stop") || !strings.HasPrefix(scene, "scene.") || !config.EntityID.MatchString(scene) {
				return opt, errors.New("invalid fallback scene")
			}
		}
	}
	return opt, nil
}
func (c *Client) Origin() string { return c.base }
func (c *Client) Configure(opt Options) {
	c.extra = make(map[string]bool)
	for _, id := range opt.Extra {
		c.extra[id] = true
	}
	c.fallback = opt.Fallback
	c.clientID = opt.ClientID
}
func (c *Client) allowed(id string) bool {
	if strings.HasPrefix(id, "switch.") || strings.HasPrefix(id, "automation.") {
		return config.EntityID.MatchString(id) && c.extra[id]
	}
	return config.EntityID.MatchString(id)
}
func (c *Client) device(e entity) Device {
	d := e.device()
	d.Fallback = c.fallback[d.ID]
	return d
}
