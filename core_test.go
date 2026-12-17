
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestDemoIndicators(t *testing.T) {
	r := Analyze(DemoInput())
	if r.Summary.Contracts != 8 || r.Summary.Expired != 1 || r.Summary.Expiring60 != 3 {
		t.Fatalf("unexpected summary %+v", r.Summary)
	}
	if r.Largest != "Construtora Alicerce" || r.Summary.ActiveValue <= 0 {
		t.Fatalf("largest/active wrong: %s %.2f", r.Largest, r.Summary.ActiveValue)
	}
	if r.Items[0].Bucket != "expired" {
		t.Fatalf("items sorted by expiry, first=%+v", r.Items[0])
	}
}
func TestEmptyPortfolio(t *testing.T) {
	r := Analyze(Input{Reference: "2026-12-17"})
	if r.Summary.Contracts != 0 || r.Summary.Average != 0 {
		t.Fatalf("empty should be zero: %+v", r.Summary)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "#7c7cf4") {
		t.Fatal("grafico not deterministic/indigo")
	}
}
func TestHealthAndDemoAPI(t *testing.T) {
	for path, want := range map[string]string{"/api/health": `"porta":12600`, "/api/demo": `"headline"`} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s -> %d %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/contracts", strings.NewReader(`{"reference":"2026-12-17","contracts":[]}`)))
	if rec.Code != 200 {
		t.Fatalf("POST contracts %d", rec.Code)
	}
}
func keysOf(t *testing.T, dict map[string]any, lang string) []string {
	t.Helper()
	sub, ok := dict[lang].(map[string]any)
	if !ok {
		t.Fatalf("missing dict %s", lang)
	}
	keys := []string{}
	for k, v := range sub {
		if s, ok := v.(string); !ok || strings.TrimSpace(s) == "" {
			t.Fatalf("empty %s.%s", lang, k)
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func TestTrilingualPageAndReadmes(t *testing.T) {
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatal("i18n JSON missing")
	}
	var dict map[string]any
	if err := json.Unmarshal([]byte(m[1]), &dict); err != nil {
		t.Fatal(err)
	}
	en := keysOf(t, dict, "en")
	for _, l := range []string{"pt", "es"} {
		if strings.Join(keysOf(t, dict, l), ",") != strings.Join(en, ",") {
			t.Fatalf("key mismatch %s", l)
		}
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1260-lang") || "en"`, `localStorage.setItem("ara1260-lang"`, `<html lang="en">`} {
		if !strings.Contains(paginaHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		head := string(data)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(string(data), "assets/demo.gif") || !strings.Contains(string(data), "127.0.0.1:12600") {
			t.Fatalf("%s missing demo/port", f)
		}
	}
}
