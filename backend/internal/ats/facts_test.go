package ats

import (
	"strings"
	"testing"
)

func TestValidateRejectsInventedFacts(t *testing.T) {
	r := sample()
	r.Rewrites[0].After = "Desarrollé la API de pagos en Go y Kubernetes, reduciendo la latencia un 40%."
	r.Rewrites[1].After = "Go, PostgreSQL, CI/CD, sinergias"
	err := Validate(r)
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{
		"rewrites[0]: after tiene números que no están en el CV (40)",
		"rewrites[0]: un rephrase no puede agregar tecnologías que el CV no menciona (Kubernetes)",
		"rewrites[1]: after usa frases cliché que el CV no tiene (sinergia)",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
}

func TestRewriteFactsAllowed(t *testing.T) {
	cv := "Lideré un equipo de 5 personas en 2021. Apasionado por el backend. Docker."
	kws := []Keyword{
		{Keyword: "Kubernetes", Status: "missing", Aliases: []string{"K8s"}},
		{Keyword: "Docker", Status: "found"},
		{Keyword: "Buenas prácticas de desarrollo", Status: "partial"},
	}
	for _, rw := range []Rewrite{
		{Type: RewriteRephrase, After: "Lideré un equipo de 5 personas desde 2021, reduciendo costos un [X%]."},
		{Type: RewriteRephrase, After: "Apasionado por el backend con Docker."},          // cliché already in the CV
		{Type: RewriteRephrase, After: "Apliqué buenas prácticas de desarrollo."},        // posting keyword
		{Type: RewriteAddKeyword, After: "Docker, Kubernetes (K8s), 3 años de Postgres"}, // add_keyword may add both
		{Type: RewriteRephrase, After: "Integré la API de Google."},                      // "Go" is not in "Google"
		{Type: RewriteRephrase, After: "Guardé archivos en S3 con OAuth2 y medí p95."},   // digits inside names
	} {
		if errs := checkRewriteFacts(0, rw, cv, kws); len(errs) > 0 {
			t.Errorf("%q: unexpected %v", rw.After, errs)
		}
	}
	if errs := checkRewriteFacts(0, Rewrite{Type: RewriteRephrase, After: "Desplegué en k8s."}, cv, kws); len(errs) != 1 {
		t.Errorf("alias of a missing keyword must fail, got %v", errs)
	}
	if errs := checkRewriteFacts(0, Rewrite{Type: RewriteRephrase, After: "Bajé la latencia a 380ms y 2.5 s."}, cv, kws); len(errs) != 1 ||
		!strings.Contains(errs[0], "(380, 2.5)") {
		t.Errorf("numbers with units must be checked, got %v", errs)
	}
	if errs := checkRewriteFacts(0, Rewrite{Type: RewriteRephrase, After: "Leveraged a robust, seamless stack."}, cv, kws); len(errs) != 1 ||
		!strings.Contains(errs[0], "leverag, robust, seamless") {
		t.Errorf("clichés must be listed, got %v", errs)
	}
}
