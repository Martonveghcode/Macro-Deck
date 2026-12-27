package windows

import (
	"testing"
	"time"
)

func TestReadDevices(t *testing.T) {
	var s Sampler
	s.Sample()
	time.Sleep(time.Second)
	data := s.Sample()
	if _, ok := data["memory"]; !ok {
		t.Fatal("no RAM information")
	}
	a, _ := Audio("", 0)
	for _, b := range Batteries() {
		if b.Connected != nil {
			t.Log("connected", *b.Connected)
		} else {
			t.Log("status unknown")
		}
	}
	t.Log("metrics", data, "volume detected", a.Volume != nil, "mic detected", a.Muted != nil, "batteries", len(Batteries()))
}
