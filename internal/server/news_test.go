package server

import (
	"context"
	"macrodeck/internal/config"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBrief(t *testing.T) {
	if !searched([]byte(`{"type":"item.completed","item":{"type":"web_search"}}`)) || searched([]byte(`{"type":"item.started","item":{"type":"web_search"}}`)) {
		t.Fatal("web search check")
	}
	b, err := parseBulletin([]byte(`{"headline":"Test update","summary":"`+strings.Repeat("word ", 45)+`","source":"https://example.org/article"}`), false)
	if err != nil || len(strings.Fields(b.Summary)) != 45 {
		t.Fatal(b, err)
	}
	if _, err := parseBulletin([]byte(`{"headline":"test","summary":"test","source":"javascript:alert(1)"}`), false); err == nil {
		t.Fatal("unsafe link")
	}
}
func TestLiveBrief(t *testing.T) {
	if os.Getenv("MACRODECK_TEST_NEWS") != "1" {
		t.Skip("opt in to a real Luna web search")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b, err := research(ctx, config.Widget{Topic: "space exploration"}, 60)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("verified live search", len(strings.Fields(b.Headline+" "+b.Summary)), "words")
}

func TestModelCatalog(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CODEX_HOME", dir)
	if err := os.WriteFile(filepath.Join(dir, "models_cache.json"), []byte(`{"models":[{"slug":"gpt-7-test","visibility":"list"},{"slug":"gpt-hidden","visibility":"hide"},{"slug":"gpt-6-astra","visibility":"list"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	new(newsService).models(w, nil)
	if strings.TrimSpace(w.Body.String()) != `["gpt-7-test"]` {
		t.Fatal(w.Body.String())
	}
}

func TestNewsInstructions(t *testing.T) {
	for _, hide := range []bool{false, true} {
		w := config.Widget{Topic: "unique test topic", HideSources: hide, SiteCount: 4}
		prompt := newsInstructions(w, 107)
		if len(strings.Fields(prompt)) >= 100 || strings.Contains(prompt, w.Topic) || !strings.Contains(prompt, "107") || !strings.Contains(prompt, "4 different") || strings.Contains(prompt, "Omit sources") != hide {
			t.Error(prompt)
		}
		w.SiteCount = 0
		if strings.Contains(newsInstructions(w, 107), "publishers") {
			t.Error("source variety should be optional")
		}
	}
	result, err := parseBulletin([]byte(`{"headline":"News","summary":"Latest","source":""}`), true)
	if err != nil || result.Source != "" {
		t.Error("hidden sources required a link")
	}
}
