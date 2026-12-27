package server

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBrief(t *testing.T) {
	if !searched([]byte(`{"type":"item.completed","item":{"type":"web_search"}}`)) || searched([]byte(`{"type":"item.started","item":{"type":"web_search"}}`)) {
		t.Fatal("web search check")
	}
	b, err := parseBulletin([]byte(`{"headline":"Test update","summary":"` + strings.Repeat("word ", 45) + `","source":"https://example.org/article"}`))
	if err != nil || len(strings.Fields(b.Headline+" "+b.Summary)) != 34 {
		t.Fatal(b, err)
	}
	if _, err := parseBulletin([]byte(`{"headline":"test","summary":"test","source":"javascript:alert(1)"}`)); err == nil {
		t.Fatal("unsafe link")
	}
}
func TestLiveBrief(t *testing.T) {
	if os.Getenv("MACRODECK_TEST_NEWS") != "1" {
		t.Skip("opt in to a real Luna web search")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b, err := research(ctx, "space exploration")
	if err != nil {
		t.Fatal(err)
	}
	t.Log("verified live search", len(strings.Fields(b.Headline+" "+b.Summary)), "words")
}
