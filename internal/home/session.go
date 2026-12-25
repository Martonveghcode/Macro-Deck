package home

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// A normal Home Assistant login can refresh its short-lived bearer token.
// A manually paired long-lived token is already suitable for direct use.

func (c *Client) clearAccess() {
	c.auth.Lock()
	defer c.auth.Unlock()
	c.access = ""
	c.expires = time.Time{}
}
func (c *Client) accessToken(ctx context.Context, credential string) (string, error) {
	if !strings.HasPrefix(credential, "refresh:") {
		return credential, nil
	}
	c.auth.Lock()
	defer c.auth.Unlock()
	if time.Now().Before(c.expires) {
		return c.access, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	params := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {credential[8:]}}
	if c.clientID != "" {
		params.Set("client_id", c.clientID)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.base+"/auth/token", strings.NewReader(params.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.http.Do(req)
	if err != nil {
		return "", errors.New("cannot reach Home Assistant")
	}
	defer res.Body.Close()
	if res.StatusCode == 400 || res.StatusCode == 401 {
		return "", rejected
	}
	var body struct {
		Access  string `json:"access_token"`
		Seconds int    `json:"expires_in"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&body) != nil || body.Access == "" {
		return "", errors.New("could not refresh Home Assistant session")
	}
	c.access = body.Access
	c.expires = time.Now().Add(time.Duration(body.Seconds-60) * time.Second)
	return c.access, nil
}
