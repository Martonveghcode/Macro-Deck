package server

import (
	"context"
	"io"
	"net/http"
	"testing"
	"testing/fstest"

	"macrodeck/internal/config"
	"macrodeck/internal/macros"
	"macrodeck/internal/state"
)

// BenchmarkDispatch exercises actual authenticated loopback requests and a
// connected SSE reader. The timed client runs inside the Go test process.
func BenchmarkDispatch(b *testing.B) {
	d := config.Deck{Timeout: 5000, Workers: 3}
	for _, id := range []string{"a", "b", "c", "d"} {
		d.Macros = append(d.Macros, config.Macro{Button: config.Button{ID: id}})
	}
	s := state.New(d)
	e := macros.New(d, nil, nil, s)
	srv, err := Listen(0, fstest.MapFS{}, s, e)
	if err != nil {
		b.Fatal(err)
	}
	go srv.Serve()
	defer e.Shutdown(context.Background())
	defer srv.Shutdown(context.Background())
	client := http.Client{}
	defer client.CloseIdleConnections()
	send := func(method, path string, status int) *http.Response {
		req, err := http.NewRequest(method, "http://"+srv.host+"/api/"+path, nil)
		if err != nil {
			b.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+srv.key)
		res, err := client.Do(req)
		if err != nil {
			b.Fatal(err)
		}
		if res.StatusCode != status {
			b.Fatal(res.StatusCode)
		}
		return res
	}
	events := send("GET", "events", 200)
	defer events.Body.Close()
	go io.Copy(io.Discard, events.Body)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		res := send("POST", "run/"+d.Macros[i%4].ID, 202)
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		i++
	}
}
