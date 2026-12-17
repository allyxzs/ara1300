package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1300"`) || !strings.Contains(rec.Body.String(), `"porta":13000`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/curate", strings.NewReader(`{"items":[{"title":"Foto","year":1932,"place":"Praça","type":"photo","condition":"fading","significance":8,"fragility":8,"provenance":5,"digitized":false}]}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":1`) {
		t.Fatalf("curate: %d %s", rec.Code, rec.Body.String())
	}
	_ = http.MethodGet
}

func TestPageTrilingual(t *testing.T) {
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1300-lang")`, `localStorage.setItem("ara1300-lang"`} {
		if !strings.Contains(pageHTML, marker) {
			t.Fatalf("missing %s", marker)
		}
	}
	keys := []string{"title", "subtitle", "timeline", "detail", "ranking", "try_title", "tryhint", "run", "items", "span", "urgent", "notdigitized", "priority", "significance", "fragility", "provenance", "place", "condition", "age", "digitized", "not_digitized", "before_1900", "document", "photo", "object", "audio", "building", "urgent_l", "high", "medium", "low", "stabilize", "digitize", "research_provenance", "exhibit", "contextualize", "ok", "err", "limits", "1900_1949", "1950_1999", "2000_plus"}
	en := strings.Split(pageHTML, `"pt": {`)[0]
	pt := strings.Split(strings.Split(pageHTML, `"pt": {`)[1], `"es": {`)[0]
	es := strings.Split(pageHTML, `"es": {`)[1]
	for _, k := range keys {
		pat := `"` + k + `":`
		if !strings.Contains(en, pat) || !strings.Contains(pt, pat) || !strings.Contains(es, pat) {
			t.Fatalf("key %s missing in a language", k)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s missing links/demo", f)
		}
	}
}
