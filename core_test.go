package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoPlan(t *testing.T) {
	p := BuildPlan(DemoInput())
	if len(p.KitOwned) != 4 || len(p.KitMissing) != 2 {
		t.Fatalf("kit owned=%v missing=%v", p.KitOwned, p.KitMissing)
	}
	if p.TotalMinutes != 8 || len(p.Steps) != 5 {
		t.Fatalf("total=%d steps=%d", p.TotalMinutes, len(p.Steps))
	}
}

func TestPlanFitsMinutes(t *testing.T) {
	p := BuildPlan(Input{MinutesPerDay: 6, Owned: Essentials})
	if p.TotalMinutes > 6 {
		t.Fatalf("plan exceeds minutes: %d", p.TotalMinutes)
	}
}

func TestPainFirst(t *testing.T) {
	p := BuildPlan(Input{MinutesPerDay: 8, Pain: true})
	if len(p.Recommendations) == 0 || p.Recommendations[0] != "see_dentist_promptly" {
		t.Fatalf("recs=%v", p.Recommendations)
	}
}

func TestBracesAddsStep(t *testing.T) {
	p := BuildPlan(Input{MinutesPerDay: 12, Braces: true, Owned: Essentials})
	found := false
	for _, s := range p.Steps {
		if s.Name == "around_brackets" {
			found = true
		}
	}
	if !found {
		t.Fatal("braces step missing")
	}
}

func TestTrilingualParity(t *testing.T) {
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(I18NJSON), &dict); err != nil {
		t.Fatal(err)
	}
	en := dict["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dict[lang]) != len(en) {
			t.Fatalf("%s keys %d != en %d", lang, len(dict[lang]), len(en))
		}
		for k := range en {
			if dict[lang][k] == "" {
				t.Fatalf("%s.%s empty", lang, k)
			}
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `lang="en"`} {
		if !strings.Contains(Pagina, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(f)
		}
	}
	b, _ := os.ReadFile("README.md")
	for _, s := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
		if !strings.Contains(string(b), s) {
			t.Fatalf("README missing %s", s)
		}
	}
}
