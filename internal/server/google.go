package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"macrodeck/internal/config"
	"macrodeck/internal/secret"
)

const googlePurpose = "MacroDeck Google OAuth"
const calendarScope = "https://www.googleapis.com/auth/calendar.readonly"
const tasksScope = "https://www.googleapis.com/auth/tasks"

type googleGrant struct {
	ID, Secret      string
	Calendar, Tasks bool
	Token           oauth2.Token
	CalendarCacheID string `json:",omitempty"`
}
type googleService struct {
	mu              sync.Mutex
	agendaMu        sync.Mutex
	taskCache       map[string]*taskEntry
	agendaPeriod    time.Time
	agendaCache     []googleAgendaWindow
	calendarVersion uint64
	transport       http.RoundTripper
	file            string
	grant           *googleGrant
	pending         *http.Server
	failure         string
}

func (g *googleGrant) config() oauth2.Config {
	c := oauth2.Config{ClientID: g.ID, ClientSecret: g.Secret, Endpoint: oauth2.Endpoint{
		AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}}
	if g.Calendar {
		c.Scopes = append(c.Scopes, calendarScope)
	}
	if g.Tasks {
		c.Scopes = append(c.Scopes, tasksScope)
	}
	return c
}

func (g *googleService) client() *http.Client {
	return &http.Client{Transport: g.transport, Timeout: 18 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func (g *googleService) load() {
	data, err := os.ReadFile(g.file)
	if os.IsNotExist(err) {
		return
	}
	raw, err := secret.Protect(data, googlePurpose, false)
	defer clear(raw)
	var grant googleGrant
	if err != nil || json.Unmarshal(raw, &grant) != nil {
		g.failure = "Could not read the Google connection. Reconnect on this PC."
		return
	}
	if grant.Calendar && grant.CalendarCacheID == "" {
		// Upgrade existing connections without requiring sign-in again.
		grant.CalendarCacheID = fmt.Sprintf("%x", sha256.Sum256([]byte(grant.ID+"\x00"+grant.Token.RefreshToken)))
	}
	g.grant = &grant
}
func (g *googleService) save(grant *googleGrant) error {
	raw, err := json.Marshal(grant)
	if err != nil {
		return err
	}
	defer clear(raw)
	data, err := secret.Protect(raw, googlePurpose, true)
	if err != nil {
		return err
	}
	if err = config.Replace(g.file, data); err == nil {
		g.grant = grant
	}
	return err
}
func (g *googleService) status(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	reply(w, 200, map[string]any{"calendar": g.grant != nil && g.grant.Calendar, "tasks": g.grant != nil && g.grant.Tasks, "pending": g.pending != nil, "error": g.failure})
}

func (g *googleService) configure(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID, Secret                  string
		Tasks, Calendar, Disconnect bool
	}
	if !readJSON(w, r, 4096, &body) {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.pending != nil {
		g.pending.Close()
		g.pending = nil
	}
	g.failure = ""
	if body.Disconnect {
		if err := os.Remove(g.file); err != nil && !os.IsNotExist(err) {
			http.Error(w, "Could not disconnect Google.", 500)
			return
		}
		g.grant = nil
		g.invalidateWidgets()
		w.WriteHeader(204)
		return
	}
	if body.ID == "" && g.grant != nil {
		body.ID, body.Secret = g.grant.ID, g.grant.Secret
	}
	if !strings.HasSuffix(body.ID, ".apps.googleusercontent.com") || body.Secret == "" || (!body.Calendar && !body.Tasks) {
		http.Error(w, "Choose a Google Desktop app client JSON and at least one service.", 400)
		return
	}
	grant := &googleGrant{ID: body.ID, Secret: body.Secret, Calendar: body.Calendar, Tasks: body.Tasks}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		http.Error(w, "Could not start Google sign-in.", 500)
		return
	}
	c := grant.config()
	c.RedirectURL = "http://" + listener.Addr().String() + "/"
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	srv := &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: 25 * time.Second, MaxHeaderBytes: 8192}
	g.pending = srv
	finish := func(token *oauth2.Token) bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.pending != srv {
			return false
		}
		g.pending = nil
		listener.Close()
		if token != nil && token.RefreshToken != "" {
			grant.Token = *token
			grant.CalendarCacheID = rand.Text()
			if g.save(grant) == nil {
				g.invalidateWidgets()
				return true
			}
		}
		g.failure = "Google sign-in failed or expired. Grant the selected permissions and try again."
		return false
	}
	timer := time.AfterFunc(5*time.Minute, func() { finish(nil) })
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		q := r.URL.Query()
		if r.Method != "GET" || r.Host != listener.Addr().String() || r.URL.Path != "/" || q.Get("state") != state {
			http.Error(w, "Invalid sign-in request.", 400)
			return
		}
		defer timer.Stop()
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		var token *oauth2.Token
		if code := q.Get("code"); code != "" {
			token, _ = c.Exchange(context.WithValue(ctx, oauth2.HTTPClient, g.client()), code, oauth2.VerifierOption(verifier))
			if token != nil {
				granted, _ := token.Extra("scope").(string)
				for _, scope := range c.Scopes {
					if granted != "" && !slices.Contains(strings.Fields(granted), scope) {
						token = nil
						break
					}
				}
			}
		}
		if !finish(token) {
			http.Error(w, "Google sign-in failed. Return to Macro Deck to retry.", 400)
			return
		}
		fmt.Fprint(w, "Google connected. Close this tab and return to Macro Deck.")
	})
	go srv.Serve(listener)
	reply(w, 200, map[string]string{"url": c.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"), oauth2.S256ChallengeOption(verifier))})
}
func (g *googleService) calendarEnabled() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.grant != nil && g.grant.Calendar
}
func (g *googleService) token(ctx context.Context, tasks bool) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.grant == nil || tasks && !g.grant.Tasks || !tasks && !g.grant.Calendar {
		return "", errors.New("connect Google in Widgets")
	}
	grant := *g.grant
	if !grant.Token.Valid() {
		c := grant.config()
		token, err := c.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, g.client()), &grant.Token).Token()
		if err != nil {
			return "", errors.New("reconnect Google in Widgets")
		}
		grant.Token = *token
		if g.save(&grant) != nil {
			return "", errors.New("could not save Google sign-in")
		}
	}
	return grant.Token.AccessToken, nil
}

const calendarAPI = "https://www.googleapis.com/calendar/v3"
const tasksAPI = "https://tasks.googleapis.com/tasks/v1"

func (g *googleService) request(ctx context.Context, endpoint, patch string, out any) error {
	token, err := g.token(ctx, strings.HasPrefix(endpoint, tasksAPI+"/"))
	if err != nil {
		return err
	}
	method := "GET"
	if patch != "" {
		method = "PATCH"
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, strings.NewReader(patch))
	if err != nil {
		return errors.New("invalid Google request")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if patch != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := g.client().Do(req)
	if err != nil {
		return errors.New("Google is unreachable. Try again")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401:
		return errors.New("reconnect Google in Widgets")
	case 403:
		return errors.New("check Google API access and permissions")
	case 404:
		return errors.New("Google item no longer available")
	}
	if res.StatusCode != 200 || out != nil && json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(out) != nil {
		return errors.New("could not read Google response")
	}
	return nil
}

func googlePages[T any](ctx context.Context, g *googleService, endpoint string, params url.Values) ([]T, error) {
	if params == nil {
		params = url.Values{}
	}
	items := []T{}
	for {
		var page struct {
			Items         []T
			NextPageToken string
		}
		if err := g.request(ctx, endpoint+"?"+params.Encode(), "", &page); err != nil {
			return nil, err
		}
		items = append(items, page.Items...)
		if page.NextPageToken == "" {
			return items, nil
		}
		params.Set("pageToken", page.NextPageToken)
	}
}
