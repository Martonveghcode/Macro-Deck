package media

import (
	"context"
	"macrodeck/internal/state"
	"testing"
	"time"
)

func TestSessionManager(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	p := New()
	ready := make(chan state.Media, 1)
	done := make(chan error, 1)
	go func() {
		done <- p.Run(ctx, func(m state.Media) {
			select {
			case ready <- m:
			default:
			}
		})
	}()
	select {
	case m := <-ready:
		t.Logf("Windows session manager subscribed; Spotify open=%v, available=%v, playback=%s, title=%v, artwork=%v", m.Open, m.Available, m.Playback, m.Title != "", m.Artwork != "")
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("cleanup timed out")
		}
	case err := <-done:
		t.Fatalf("manager stopped: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
func TestFilter(t *testing.T) {
	for id, want := range map[string]bool{"Spotify.exe": true, "SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify": true, "chrome.exe": false, "notspotify.exe": false, "spotify.com": false} {
		if isSpotify(id) != want {
			t.Error(id)
		}
	}
}

func TestBriefWindowLoss(t *testing.T) {
	var f windowFilter
	now := time.Now()
	if !f.accept(true, now) || f.accept(false, now) || f.accept(false, now.Add(time.Second)) || !f.accept(true, now.Add(2*time.Second)) {
		t.Fatal("transient window loss closed Spotify")
	}
	if f.accept(false, now.Add(3*time.Second)) || !f.accept(false, now.Add(7*time.Second)) {
		t.Fatal("persistent close not reported")
	}
}
