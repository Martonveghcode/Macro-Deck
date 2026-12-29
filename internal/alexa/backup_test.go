package alexa

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestBackupTransport(t *testing.T) {
	if os.Getenv("MACRODECK_TEST_TUNNEL") != "1" {
		t.Skip("opt-in external tunnel test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 22*time.Second)
	defer cancel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	if err := backup(ctx, mux, func(ctx context.Context, urls <-chan string) {
		select {
		case <-ctx.Done():
			t.Error("no backup URL")
		case url := <-urls:
			t.Log("URL received")
			if !reachable(ctx, url) {
				t.Error("backup probe failed")
			}
		}
	}); err != nil {
		t.Fatal(err)
	}
}
