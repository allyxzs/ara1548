package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":15480`) ||
		!strings.Contains(rec.Body.String(), `"agente":"ara1548"`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndExplainAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "hospital_health") ||
		!strings.Contains(rec.Body.String(), "not legal advice") {
		t.Fatal("demo must carry scenarios and the legal disclaimer")
	}
	rec = httptest.NewRecorder()
	body := `{"scenarios":[{"activity":"public_transport","notice_date":"2026-12-14","planned_start":"2026-12-18","assembly_approved":true,"negotiation_attempted":true,"employer_notified":true,"public_notified":true,"minimum_staffing":true,"peaceful_picket":true}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explain", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"verdict":"ready"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explain", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad JSON should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/explain", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET on POST endpoint should 405")
	}
}

// Trilingual page: three dictionaries with the same key set, selector and
// localStorage persistence, English default.
func TestPageTrilingual(t *testing.T) {
	for _, marker := range []string{"en:{", "pt:{", "es:{", `data-lang="en"`, `data-lang="pt"`,
		`data-lang="es"`, "localStorage", "ara1548-lang", `lang="en"`} {
		if !strings.Contains(pageHTML, marker) {
			t.Fatalf("page missing %q", marker)
		}
	}
	keys := []string{"title", "subtitle", "disclaimer", "board_title", "form_title", "activity",
		"notice_date", "planned_start", "explain_btn", "demo_btn", "checklist", "timeline", "duties",
		"privacy", "score", "required_notice", "notice_given_hours", "earliest", "planned", "hours",
		"category_essential", "category_sensitive", "category_standard",
		"verdict_ready", "verdict_almost_ready", "verdict_not_ready",
		"status_ok", "status_warn", "status_missing",
		"chk_assembly", "chk_negotiation", "chk_employer_notice", "chk_notice_period",
		"chk_public_notice", "chk_minimum_staffing", "chk_peaceful_picket",
		"tl_notice_given", "tl_earliest_start", "tl_planned_start",
		"duty_minimum_service", "duty_notify_public", "duty_peaceful", "duty_access", "error_msg"}
	for _, a := range Activities() {
		keys = append(keys, "act_"+a)
	}
	for _, k := range keys {
		re := regexp.MustCompile(`[{,]` + k + `:"`)
		if n := len(re.FindAllString(pageHTML, -1)); n != 3 {
			t.Fatalf("i18n key %q appears %d times, want 3 (en/pt/es)", k, n)
		}
	}
	// legal disclaimer present in all three languages on the page
	for _, frag := range []string{"not legal advice", "não é orientação jurídica", "no es asesoramiento jurídico"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("page disclaimer missing %q", frag)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		s := string(raw)
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/logo.svg", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(s, link) {
				t.Fatalf("%s missing link to %s", f, link)
			}
		}
	}
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "not legal advice") {
		t.Fatal("README.md must carry the legal disclaimer")
	}
	pt, _ := os.ReadFile("README.pt-BR.md")
	if !strings.Contains(string(pt), "substitui advogado, sindicato ou órgão oficial") {
		t.Fatal("README.pt-BR.md must carry the legal disclaimer")
	}
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(es), "sustituye a un abogado, un sindicato ni un organismo oficial") {
		t.Fatal("README.es.md must carry the legal disclaimer")
	}
}
