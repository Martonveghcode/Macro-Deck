// Package alexa accepts signed text from the configured skill. It has no
// access to Macro Deck's editor, credentials, or action engine.
package alexa

import (
	"compress/gzip"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Alexa strips the carrier word from SearchQuery. The direct forms in
// en-US.json encode that one word in their intent name so it isn't lost.
var direct = regexp.MustCompile("^Forward([A-Z][a-z]+)Intent$")

type application struct{ ApplicationID string }
type envelope struct {
	Session struct{ Application application }
	Context struct {
		System struct{ Application application }
	}
	Request struct {
		Type, RequestID string
		Timestamp       time.Time
		Intent          struct {
			Name  string
			Slots map[string]struct{ Value string }
		}
	}
}

type handler struct {
	skillID string
	receive func(string)
	cert    verifier
	mu      sync.Mutex
	seen    map[string]time.Time
}

func New(skillID string, receive func(string)) http.Handler {
	return receiver(skillID, "", receive)
}

func receiver(skillID, key string, receive func(string)) http.Handler {
	h := &handler{skillID: skillID, receive: receive, seen: make(map[string]time.Time)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /alexa", h.handle)
	if key != "" {
		digest := sha256.Sum256([]byte(key))
		mux.HandleFunc("POST /delivery", func(w http.ResponseWriter, r *http.Request) {
			h.compact(w, r, digest[:])
		})
	}
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(204)
	})
	return mux
}

// On a slow tunnel, the relay verifies the complete Amazon signature and
// authenticates a compact receipt. Share validation and replay protection
// with the ordinary path, including during a change of tunnel.
func (h *handler) compact(w http.ResponseWriter, r *http.Request, digest []byte) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	tag, tagErr := hex.DecodeString(r.Header.Get("X-MacroDeck-Signature"))
	mac := hmac.New(sha256.New, digest)
	io.WriteString(mac, "MacroDeck Alexa delivery v1\n")
	mac.Write(raw)
	var msg struct {
		Skill, ID, Intent, Text string
		At                      time.Time
	}
	if err != nil || tagErr != nil || !hmac.Equal(tag, mac.Sum(nil)) || json.Unmarshal(raw, &msg) != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var e envelope
	e.Context.System.Application.ApplicationID = msg.Skill
	e.Request.RequestID, e.Request.Timestamp = msg.ID, msg.At
	text := instruction(msg.Intent, msg.Text)
	if !e.valid(time.Now(), h.skillID) || text == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	h.deliver(e, text)
	w.WriteHeader(http.StatusNoContent)
}

func instruction(intent, value string) string {
	text := strings.TrimSpace(value)
	if text == "" || text == "?" || len(text) > 8192 {
		return ""
	}
	if word := direct.FindStringSubmatch(intent); word != nil {
		return strings.ToLower(word[1]) + " " + text
	}
	if intent == "PromptIntent" {
		return text
	}
	return ""
}

// Limit both wire and expanded sizes. Verify exactly the bytes Alexa signed,
// including any whitespace, after transport compression is removed.
func requestBytes(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	raw := http.MaxBytesReader(w, r.Body, 256<<10)
	if r.Header.Get("Content-Encoding") != "gzip" {
		return io.ReadAll(raw)
	}
	z, err := gzip.NewReader(raw)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	return io.ReadAll(http.MaxBytesReader(w, z, 256<<10))
}

func (h *handler) handle(w http.ResponseWriter, r *http.Request) {
	body, err := requestBytes(w, r)
	var e envelope
	if err != nil || json.Unmarshal(body, &e) != nil || !e.valid(time.Now(), h.skillID) || !h.cert.authentic(r, body) {
		http.Error(w, "Invalid Alexa request", 400)
		return
	}
	result := map[string]any{"shouldEndSession": true}
	speech := ""
	req := e.Request
	switch req.Type {
	case "LaunchRequest":
		speech = ask(result)
	case "IntentRequest":
		text := instruction(req.Intent.Name, req.Intent.Slots["instruction"].Value)
		switch {
		case text != "":
			h.deliver(e, text)
			speech = "Sent to your computer."
		case req.Intent.Name == "AMAZON.StopIntent", req.Intent.Name == "AMAZON.CancelIntent", req.Intent.Name == "AMAZON.NavigateHomeIntent":
			speech = "Okay."
		default:
			speech = ask(result)
		}
	case "SessionEndedRequest":
		delete(result, "shouldEndSession")
	default:
		http.Error(w, "Unsupported request", 400)
		return
	}
	if speech != "" {
		result["outputSpeech"] = map[string]string{"type": "PlainText", "text": speech}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": "1.0", "response": result})
}

func (e envelope) valid(now time.Time, skillID string) bool {
	id := e.Context.System.Application.ApplicationID
	session := e.Session.Application.ApplicationID
	delta := now.Sub(e.Request.Timestamp)
	return skillID != "" && id == skillID && (session == "" || session == skillID) && e.Request.RequestID != "" && len(e.Request.RequestID) <= 512 && delta >= -150*time.Second && delta <= 150*time.Second
}

// A retry must get the same acknowledgement without duplicating an item,
// even after it has left the ten-entry history.
func (h *handler) deliver(e envelope, text string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	for id, until := range h.seen {
		if now.After(until) {
			delete(h.seen, id)
		}
	}
	if _, exists := h.seen[e.Request.RequestID]; !exists {
		h.receive(text)
		h.seen[e.Request.RequestID] = e.Request.Timestamp.Add(150 * time.Second)
	}
}

func ask(result map[string]any) string {
	result["shouldEndSession"] = false
	result["directives"] = []any{map[string]any{
		"type": "Dialog.ElicitSlot", "slotToElicit": "instruction",
		"updatedIntent": map[string]any{"name": "PromptIntent", "confirmationStatus": "NONE",
			"slots": map[string]any{"instruction": map[string]string{"name": "instruction", "confirmationStatus": "NONE"}}},
	}}
	return "What should I send to your computer?"
}
