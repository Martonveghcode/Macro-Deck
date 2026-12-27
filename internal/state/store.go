// Package state owns the snapshot and bounded SSE fan-out. All mutations,
// sequence numbers and subscriptions are serialized under one lock.
package state

import (
	"encoding/json"
	"macrodeck/internal/config"
	"macrodeck/internal/home"
	"sync"
)

type Media struct {
	Open      bool   `json:"open"`
	Available bool   `json:"available"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Playback  string `json:"playback"`
	Artwork   string `json:"artwork,omitempty"`
}
type Result struct {
	ID      string `json:"id"`
	Run     uint64 `json:"run"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}
type Snapshot struct {
	PressEffect string                 `json:"pressEffect,omitempty"`
	Tabs        []config.PublicTab     `json:"tabs,omitempty"`
	Markets     *config.MarketSettings `json:"markets,omitempty"`
	Profile     string                 `json:"profile"`
	Live        bool                   `json:"live"`
	Slots       []*config.Button       `json:"slots"`
	Media       Media                  `json:"media"`
	Results     map[string]Result      `json:"results"`
	Display     *config.Display        `json:"display,omitempty"`
	Home        *config.Home           `json:"home,omitempty"`
	Connection  home.View              `json:"connection"`
	Revision    uint64                 `json:"revision"`
}
type Event struct {
	Seq  uint64 `json:"seq"`
	Kind string `json:"kind"`
	Data any    `json:"data"`
}
type Store struct {
	mu   sync.Mutex
	seq  uint64
	now  Snapshot
	subs map[chan []byte]struct{}
}

func New(d config.Deck) *Store {
	return &Store{now: Snapshot{Profile: d.Profile, PressEffect: d.PressEffect, Tabs: d.PublicTabs(), Markets: d.Markets, Live: d.Live, Slots: d.Layout(), Display: d.Display.Public(), Home: d.Home, Revision: 1, Results: map[string]Result{}}, subs: map[chan []byte]struct{}{}}
}
func (s *Store) Settings(d config.Deck, revision uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now = Snapshot{Profile: d.Profile, PressEffect: d.PressEffect, Tabs: d.PublicTabs(), Markets: d.Markets, Live: d.Live, Slots: d.Layout(), Display: d.Display.Public(), Home: d.Home, Revision: revision, Connection: s.now.Connection, Media: s.now.Media, Results: map[string]Result{}}
	s.publish("snapshot", s.now)
}
func (s *Store) Home(v home.View) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.now.Connection = v
	s.publish("home", v)
}
func (s *Store) Media(m Media) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if m != s.now.Media {
		s.now.Media = m
		s.publish("media", m)
	}
}
func (s *Store) Result(r Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old := s.now.Results[r.ID]; old != r && old.Run <= r.Run {
		if len(s.now.Results) >= 256 && old.Run == 0 {
			var oldest string
			for k, entry := range s.now.Results {
				if entry.Status != "running" && (oldest == "" || entry.Run < s.now.Results[oldest].Run) {
					oldest = k
				}
			}
			delete(s.now.Results, oldest)
		}
		s.now.Results[r.ID] = r
		s.publish("result", r)
	}
}
func (s *Store) Subscribe() (<-chan []byte, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.subs) >= 16 {
		return nil, nil
	}
	ch := make(chan []byte, 32)
	snapshot, _ := json.Marshal(Event{s.seq, "snapshot", s.now})
	ch <- snapshot
	s.subs[ch] = struct{}{}
	return ch, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.subs, ch)
	}
}
func (s *Store) publish(kind string, value any) {
	s.seq++
	if len(s.subs) == 0 {
		return
	}
	payload, _ := json.Marshal(Event{s.seq, kind, value})
	for ch := range s.subs {
		select {
		case ch <- payload:
		default:
			// A slow reader will reconnect with a fresh snapshot.
			close(ch)
			delete(s.subs, ch)
		}
	}
}
