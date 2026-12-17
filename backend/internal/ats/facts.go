package ats

import (
	"fmt"
	"regexp"
	"strings"
)

// Checks that rewrites do not put in the candidate's mouth what the CV does
// not say (numbers, technologies) nor empty clichés. The prompt already asks
// for this; checking it here turns a slip into a retry instead of a CV with
// made-up facts.

// clichés are phrases that say nothing to a recruiter. A rewrite may not add
// one unless the CV already uses it. Each entry matches from a word start, so
// "robust" also covers "robusto" and "synerg" covers "synergies".
var clichés = []string{
	// English
	"passionate about", "results-oriented", "results-driven", "proven track record",
	"leverag", "spearhead", "facilitated", "synerg", "robust", "seamless",
	"cutting-edge", "innovative", "fast-paced", "demonstrated ability", "best practices",
	"team player", "go-getter", "think outside the box",
	// Spanish
	"apasionado por", "apasionada por", "orientado a resultados", "orientada a resultados",
	"orientado al logro", "orientada al logro", "trayectoria comprobada", "sinergia",
	"apalanc", "de vanguardia", "innovador", "sin fricciones", "mejores prácticas",
	"buenas prácticas", "capacidad demostrada", "mundo actual", "proactiv",
	"pensar fuera de la caja",
}

var clichéRe = func() *regexp.Regexp {
	parts := make([]string, len(clichés))
	for i, c := range clichés {
		parts[i] = regexp.QuoteMeta(c)
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(parts, "|") + `)`)
}()

var (
	placeholderRe = regexp.MustCompile(`\[[^\]\n]*\]`)
	// A token is a run of letters/digits; it counts as a number when it
	// starts with digits ("40", "2.5", "380ms", "10k"), not when the digits
	// are part of a name ("K8s", "p95", "S3", "OAuth2").
	tokenRe  = regexp.MustCompile(`[\pL\pN]+(?:[.,]\pN+)*`)
	numberRe = regexp.MustCompile(`^(\d+(?:[.,]\d+)*)\pL*$`)
)

// numbers returns the numbers written in s.
func numbers(s string) []string {
	var out []string
	for _, tok := range tokenRe.FindAllString(s, -1) {
		if m := numberRe.FindStringSubmatch(tok); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

// newClichés returns the clichés in after that neither the CV nor the
// posting's keywords already use (a posting may ask for "buenas prácticas").
func newClichés(after, cv string, keywords []Keyword) []string {
	allowed := strings.ToLower(cv)
	for _, k := range keywords {
		allowed += "\n" + strings.ToLower(k.Keyword)
	}
	var out []string
	seen := map[string]bool{}
	for _, m := range clichéRe.FindAllString(Normalize(after), -1) {
		m = strings.ToLower(m)
		if !seen[m] && !strings.Contains(allowed, m) {
			out = append(out, m)
		}
		seen[m] = true
	}
	return out
}

// newNumbers returns the numbers in after (outside [placeholders]) that do
// not appear anywhere in the CV.
func newNumbers(after, cv string) []string {
	have := map[string]bool{}
	for _, n := range numbers(cv) {
		have[n] = true
	}
	var out []string
	for _, n := range numbers(placeholderRe.ReplaceAllString(after, "")) {
		if !have[n] {
			out = append(out, n)
			have[n] = true
		}
	}
	return out
}

// containsTerm reports whether term appears in text as a whole word/phrase,
// ignoring case ("Go" is not found in "Google").
func containsTerm(text, term string) bool {
	term = strings.TrimSpace(term)
	if term == "" {
		return false
	}
	re, err := regexp.Compile(`(?i)(?:^|[^\pL\pN])` + regexp.QuoteMeta(term) + `(?:$|[^\pL\pN])`)
	return err == nil && re.MatchString(text)
}

// newMissingKeywords returns the posting's keywords marked missing (or one
// of their other names) that after mentions while the CV does not: a rephrase
// claiming a technology the candidate never wrote down.
func newMissingKeywords(after, cv string, keywords []Keyword) []string {
	var out []string
	for _, k := range keywords {
		if k.Status != "missing" {
			continue
		}
		for _, name := range append([]string{k.Keyword}, k.Aliases...) {
			if containsTerm(after, name) && !containsTerm(cv, name) {
				out = append(out, name)
				break
			}
		}
	}
	return out
}

// checkRewriteFacts returns the problems of one rewrite against the CV.
func checkRewriteFacts(i int, rw Rewrite, cv string, keywords []Keyword) []string {
	var errs []string
	if c := newClichés(rw.After, cv, keywords); len(c) > 0 {
		errs = append(errs, fmt.Sprintf("rewrites[%d]: after usa frases cliché que el CV no tiene (%s); decí el hecho concreto en su lugar",
			i, strings.Join(c, ", ")))
	}
	if rw.Type != RewriteRephrase {
		return errs
	}
	if n := newNumbers(rw.After, cv); len(n) > 0 {
		errs = append(errs, fmt.Sprintf("rewrites[%d]: after tiene números que no están en el CV (%s); no inventes cifras, usá un placeholder como [X%%]",
			i, strings.Join(n, ", ")))
	}
	if k := newMissingKeywords(rw.After, cv, keywords); len(k) > 0 {
		errs = append(errs, fmt.Sprintf("rewrites[%d]: un rephrase no puede agregar tecnologías que el CV no menciona (%s); usá un rewrite add_keyword",
			i, strings.Join(k, ", ")))
	}
	return errs
}
