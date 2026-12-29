package alexa

import (
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCompactDelivery(t *testing.T) {
	const key = "test registration"
	received := []string{}
	h := receiver("unit-test", key, func(text string) { received = append(received, text) })
	check := func(target http.Handler, skill string, stamp time.Time, secret string, want int) {
		t.Helper()
		body := fmt.Sprintf(`{"skill":%q,"id":"example","at":%q,"intent":"ForwardWriteIntent","text":"my list"}`, skill, stamp.UTC().Format(time.RFC3339))
		digest := sha256.Sum256([]byte(secret))
		mac := hmac.New(sha256.New, digest[:])
		io.WriteString(mac, "MacroDeck Alexa delivery v1\n"+body)
		r := httptest.NewRequest("POST", "/delivery", strings.NewReader(body))
		r.Header.Set("X-MacroDeck-Signature", hex.EncodeToString(mac.Sum(nil)))
		w := httptest.NewRecorder()
		target.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("got %d, want %d", w.Code, want)
		}
	}
	now := time.Now()
	check(New("unit-test", nil), "unit-test", now, key, 404)
	check(h, "other", now, key, 400)
	check(h, "unit-test", now.Add(-time.Hour), key, 400)
	check(h, "unit-test", now.Add(time.Hour), key, 400)
	check(h, "unit-test", now, "wrong", 400)
	if len(received) != 0 {
		t.Fatal("invalid packet reached inbox")
	}
	for range 2 {
		check(h, "unit-test", now, key, 204)
	}
	if len(received) != 1 || received[0] != "write my list" {
		t.Fatal(received)
	}
}

// Keep the checked-in console model and the receiver's carrier-word
// restoration in sync when adding more direct one-shot utterances.
func TestInteractionModel(t *testing.T) {
	raw, err := os.ReadFile("../../alexa/en-US.json")
	if err != nil {
		t.Fatal(err)
	}
	var model struct {
		InteractionModel struct {
			LanguageModel struct {
				InvocationName string
				Intents        []struct {
					Name    string
					Slots   []struct{ Name, Type string }
					Samples []string
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &model); err != nil {
		t.Fatal(err)
	}
	language := model.InteractionModel.LanguageModel
	if language.InvocationName != "macro inbox" {
		t.Errorf("unexpected invocation %q", language.InvocationName)
	}
	seen := map[string]bool{}
	for _, intent := range language.Intents {
		if strings.HasPrefix(intent.Name, "AMAZON.") {
			continue
		}
		if seen[intent.Name] {
			t.Errorf("duplicate intent %q", intent.Name)
		}
		seen[intent.Name] = true
		if len(intent.Slots) != 1 || intent.Slots[0].Name != "instruction" || intent.Slots[0].Type != "AMAZON.SearchQuery" {
			t.Errorf("%s must supply the instruction query", intent.Name)
		}
		if intent.Name == "PromptIntent" {
			continue
		}
		word := direct.FindStringSubmatch(intent.Name)
		if word == nil || len(intent.Samples) != 1 || intent.Samples[0] != strings.ToLower(word[1])+" {instruction}" {
			t.Errorf("cannot restore opening word for %q with samples %v", intent.Name, intent.Samples)
		}
	}
	if !seen["PromptIntent"] || !seen["ForwardWriteIntent"] || !seen["ForwardOpenIntent"] {
		t.Error("missing the general prompt, writing or opening intent")
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestSigningURL(t *testing.T) {
	for _, u := range []string{"http://s3.amazonaws.com/echo.api/test", "https://s3.amazonaws.com.evil.invalid/echo.api/test", "https://s3.amazonaws.com/echo.api/../bad", "https://s3.amazonaws.com/echo.api/%2e%2e/bad", "https://s3.amazonaws.com:442/echo.api/test", "https://foo@s3.amazonaws.com/echo.api/test", "https://s3.amazonaws.com/other/test"} {
		if signingURL(u) != "" {
			t.Error(u)
		}
	}
	if signingURL("https://S3.amazonaws.com:443/echo.api/../echo.api//abc.pem#ignored") != "https://s3.amazonaws.com/echo.api/abc.pem" {
		t.Error("normalization")
	}
}

const testSkill = "amzn1.ask.skill.00000000-0000-0000-0000-000000000001"

func TestSignedRequest(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), DNSNames: []string{"echo-api.amazon.com"}, KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	var texts []string
	h := handler{skillID: testSkill, seen: map[string]time.Time{}, receive: func(s string) { texts = append(texts, s) }}
	h.cert.roots = roots
	hits := 0
	h.cert.client = &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		hits++
		data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
	})}
	const format = `{"context":{"System":{"application":{"applicationId":%q}}},"request":{"requestId":"id","timestamp":%q,"type":%q,"intent":{"name":"PromptIntent","slots":{"instruction":{"value":"hello from the kitchen"}}}}}`
	body := fmt.Sprintf(format, testSkill, now.Format(time.RFC3339), "IntentRequest")
	send := func(raw string, tamper bool, want int) string {
		t.Helper()
		sum := sha256.Sum256([]byte(raw))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
		if err != nil {
			t.Fatal(err)
		}
		if tamper {
			raw += " "
		}
		req := httptest.NewRequest("POST", "/alexa", strings.NewReader(raw))
		if strings.Contains(raw, "ForwardWriteIntent") || tamper {
			var data bytes.Buffer
			z := gzip.NewWriter(&data)
			io.WriteString(z, raw)
			z.Close()
			req = httptest.NewRequest("POST", "/alexa", &data)
			req.Header.Set("Content-Encoding", "gzip")
		}
		req.Header.Set("Signature-256", base64.StdEncoding.EncodeToString(sig))
		req.Header.Set("SignatureCertChainUrl", "https://s3.amazonaws.com/echo.api/sign.pem")
		w := httptest.NewRecorder()
		h.handle(w, req)
		if w.Code != want {
			t.Fatalf("status %d, want %d", w.Code, want)
		}
		return w.Body.String()
	}
	send(body, true, 400)
	send(strings.Replace(body, testSkill, "other", 1), false, 400)
	for _, offset := range []time.Duration{-155, 155} {
		send(fmt.Sprintf(format, testSkill, now.Add(offset*time.Second).Format(time.RFC3339), "IntentRequest"), false, 400)
	}
	if len(texts) != 0 {
		t.Fatal("invalid request reached the inbox")
	}
	for range 2 {
		out := send(body, false, 200)
		if !strings.Contains(out, "Sent to your computer.") || !json.Valid([]byte(out)) {
			t.Fatal(out)
		}
	}
	out := send(strings.Replace(body, "IntentRequest", "LaunchRequest", 1), false, 200)
	if !strings.Contains(out, "Dialog.ElicitSlot") {
		t.Fatal(out)
	}
	if len(texts) != 1 || texts[0] != "hello from the kitchen" || hits != 1 {
		t.Fatal(texts, hits)
	}
	directRequest := strings.NewReplacer("PromptIntent", "ForwardWriteIntent", `"id"`, `"id2"`).Replace(body)
	send(directRequest, false, 200)
	if len(texts) != 2 || texts[1] != "write hello from the kitchen" {
		t.Fatal(texts)
	}
	// "Ask macro inbox to open ..." supplies the first verb via the intent.
	// Keep the second verb in the slot and confirm without eliciting another turn.
	openRequest := strings.NewReplacer("PromptIntent", "ForwardOpenIntent", `"id"`, `"id3"`,
		"hello from the kitchen", "my browser and open YouTube in it").Replace(body)
	out = send(openRequest, false, 200)
	if len(texts) != 3 || texts[2] != "open my browser and open YouTube in it" ||
		!strings.Contains(out, "Sent to your computer.") || !strings.Contains(out, `"shouldEndSession":true`) || strings.Contains(out, "Dialog.ElicitSlot") {
		t.Fatal(texts, out)
	}
}

func TestIsolatedReceiver(t *testing.T) {
	handler := New(testSkill, func(string) { t.Fatal("unsigned prompt") })
	for _, path := range []string{"/prompt", "/prompt/history", "/api/events", "/api/run/example", "/settings", "/"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Errorf("%s returned %d", path, w.Code)
		}
	}
}
