package state

import (
	"encoding/json"
	"macrodeck/internal/config"
	"testing"
)

func TestFanoutAndResync(t *testing.T) {
	s := New(config.Deck{})
	slow, detach := s.Subscribe()
	defer detach()
	fast, stop := s.Subscribe()
	defer stop()
	<-fast
	s.Media(Media{})
	select {
	case <-fast:
		t.Fatal("unchanged state was sent")
	default:
	}
	for i := 1; i <= 100; i++ {
		r := Result{ID: "test", Run: uint64(i), Status: "success"}
		s.Result(r)
		s.Result(r)
		var evt Event
		if err := json.Unmarshal(<-fast, &evt); err != nil || evt.Seq != uint64(i) || evt.Kind != "result" {
			t.Fatal(evt)
		}
	}
	for i := 0; i < 32; i++ {
		<-slow
	}
	if _, ok := <-slow; ok {
		t.Fatal("slow subscriber still registered")
	}
	again, off := s.Subscribe()
	defer off()
	var event struct {
		Seq  uint64
		Kind string
		Data Snapshot
	}
	if err := json.Unmarshal(<-again, &event); err != nil || event.Seq != 100 || event.Kind != "snapshot" || event.Data.Results["test"].Run != 100 {
		t.Fatal(event)
	}
}
func TestBoundedSubscriptions(t *testing.T) {
	s := New(config.Deck{})
	for range 16 {
		ch, stop := s.Subscribe()
		if ch == nil {
			t.Fatal("early refusal")
		}
		defer stop()
	}
	if ch, _ := s.Subscribe(); ch != nil {
		t.Fatal("accepted too many clients")
	}
}
