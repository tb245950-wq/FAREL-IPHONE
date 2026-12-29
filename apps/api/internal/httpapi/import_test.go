package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestCanonicalIdentityV1(t *testing.T) {
	cases := []struct{ input, want string }{
		{"HTTPS://EXAMPLE.TEST:443/App/%2f?q=1&q=2#part", "https://example.test/App/%2f?q=1&q=2#part"},
		{"http://EXAMPLE.TEST:80/app/", "http://example.test/app/"},
		{"https://example.test/app?a=1&a=2", "https://example.test/app?a=1&a=2"},
	}
	for _, x := range cases {
		got, err := canonicalURL(x.input)
		if err != nil || got != x.want {
			t.Fatalf("canonical %q = %q, %v", x.input, got, err)
		}
	}
	distinct := []string{"https://example.test/app?a=1", "https://example.test/app?a=2", "https://example.test/app?a=1&a=2", "https://example.test/app?a=2&a=1", "https://example.test/App?a=1", "https://example.test/app/?a=1", "http://example.test/app?a=1"}
	seen := map[string]bool{}
	for _, raw := range distinct {
		got, err := canonicalURL(raw)
		if err != nil || seen[got] {
			t.Fatalf("distinct URL merged: %q", raw)
		}
		seen[got] = true
	}
	if hashParts("v1", "org", "target", "nuclei", "rule", "GET", "q", distinct[0]) == hashParts("v1", "org", "target", "zap", "rule", "GET", "q", distinct[0]) {
		t.Fatal("cross-tool identity merged")
	}
	if hashParts("v1", "org", "target", "nuclei", "rule", "GET", "q", distinct[0]) == hashParts("v1", "org", "target", "nuclei", "rule", "POST", "q", distinct[0]) {
		t.Fatal("HTTP method identity merged")
	}
	if _, err := canonicalURL("https://user:secret@example.test/app"); err == nil {
		t.Fatal("credential URL accepted")
	}
}
func TestSupportedOfflineReportShapes(t *testing.T) {
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	record := map[string]any{"template-id": "synthetic-id", "info": map[string]any{"name": "synthetic", "severity": "high"}, "matched-at": "https://example.test/app", "method": "GET", "timestamp": stamp}
	raw, _ := json.Marshal(record)
	items, err := parseReport("nuclei-jsonl", append(raw, '\n'))
	if err != nil || len(items) != 1 || items[0].Source != "nuclei" {
		t.Fatalf("nuclei parse: %v", err)
	}
	zap := `{"created":"` + stamp + `","@version":"synthetic","site":[{"alerts":[{"pluginid":"10001","name":"synthetic","riskcode":"2","instances":[{"uri":"https://example.test/app","method":"POST","param":"q"}]}]}]}`
	items, err = parseReport("zap-traditional-json", []byte(zap))
	if err != nil || len(items) != 1 || items[0].Source != "zap" || items[0].Location != "q" {
		t.Fatalf("zap parse: %v", err)
	}
	if _, err = parseReport("nuclei-jsonl", []byte(strings.ReplaceAll(string(raw), `"method":"GET"`, ``))); err == nil {
		t.Fatal("ambiguous method accepted")
	}
	if _, err = parseReport("zap-sarif-json", []byte(zap)); err == nil {
		t.Fatal("unsupported format accepted")
	}
}
