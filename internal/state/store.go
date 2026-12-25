// Package state owns the snapshot and bounded SSE fan-out. All mutations,
// sequence numbers and subscriptions are serialized under one lock.
package state

import (
	"encoding/json"
	"macrodeck/internal/config"
	"sync"
)

type Media struct {
	Available bool   `json:"available"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Playback  string `json:"playback"`
}
type Result struct {
	ID      string `json:"id"`
	Run     uint64 `json:"run"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}
type Snapshot struct {
	Profile string            `json:"profile"`
	Live    bool              `json:"live"`
	Slots   []*config.Button  `json:"slots"`
	Media   Media             `json:"media"`
	Results map[string]Result `json:"results"`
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
	return &Store{now: Snapshot{Profile: d.Profile, Live: d.Live, Slots: d.Layout(), Results: map[string]Result{}}, subs: map[chan []byte]struct{}{}}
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
