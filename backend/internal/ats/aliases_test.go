package ats

import (
	"strings"
	"testing"
)

func TestContainsTerm(t *testing.T) {
	cases := []struct {
		text, term string
		want       bool
	}{
		{"Stack: React, Node.js y Git", "React", true},
		{"Stack: React, Node.js y Git", "react", true},
		{"Usé React.js en el front", "React", false},
		{"Usé React.js en el front", "React.js", true},
		{"Apps con React Native", "React", false},
		{"Apps con React Native", "React Native", true},
		{"Backend en Node.js", "JS", false},
		{"Backend en Node.js.", "Node.js", true},
		{"ASP.NET Core", ".NET", false},
		{"Experiencia en .NET 8", ".NET", true},
		{"C# y C++", "C#", true},
		{"C# y C++", "C", false},
		{"C# y C++", "C++", true},
		{"Servicios en Go", "Go", true},
		{"Me gusta ir a go karts", "Go", false},
		{"Me gusta Google", "Go", false},
		{"PostgreSQL 15", "SQL", false},
		{"CI/CD con GitHub Actions", "GitHub", false},
		{"CI/CD con GitHub Actions", "GitHub Actions", true},
		{"repos en GitHub.", "GitHub", true},
		{"**Herramientas:** Git, Docker", "Git", true},
	}
	for _, c := range cases {
		if got := ContainsTerm(c.text, c.term); got != c.want {
			t.Errorf("ContainsTerm(%q, %q) = %v, want %v", c.text, c.term, got, c.want)
		}
	}
}

func variantTerms(s AliasSuggestion) []string {
	var out []string
	for _, v := range s.Variants {
		out = append(out, v.Term)
	}
	return out
}

func TestAliases(t *testing.T) {
	r := &Report{
		CVMarkdown: "# Ana\n\n## Habilidades\n- React, Node.js, GitHub, PostgreSQL\n- Inglés avanzado",
		Keywords: []Keyword{
			{Keyword: "ReactJS", Importance: "required", Status: "partial"},
			{Keyword: "Git", Importance: "required", Status: "partial"},
			{Keyword: "Bitbucket", Importance: "preferred", Status: "missing"},
			{Keyword: "Kubernetes", Importance: "preferred", Status: "missing"},
			{Keyword: "Experiencia con Node.js", Importance: "required", Status: "found"},
			{Keyword: "Inglés", Importance: "required", Status: "found"},
		},
	}
	got := r.Aliases()
	byKey := map[string]AliasSuggestion{}
	for _, s := range got {
		byKey[s.Keyword] = s
	}

	react, ok := byKey["ReactJS"]
	if !ok || react.Have != "React" || strings.Join(variantTerms(react), ",") != "React.js,ReactJS" {
		t.Fatalf("react: %+v", react)
	}
	for _, v := range react.Variants {
		if v.Related {
			t.Errorf("%s should be a spelling, not a related product", v.Term)
		}
	}
	if !react.Variants[1].InPosting {
		t.Errorf("ReactJS is the posting's spelling: %+v", react.Variants[1])
	}

	// GitHub in the CV implies Git; Bitbucket (asked by the posting) must be
	// confirmed; GitLab is not offered because the posting does not ask for it.
	git, ok := byKey["Git"]
	if !ok || git.Have != "GitHub" {
		t.Fatalf("git: %+v", git)
	}
	want := map[string]bool{"Git": false, "Bitbucket": true}
	if len(git.Variants) != len(want) {
		t.Fatalf("git variants: %v", variantTerms(git))
	}
	for _, v := range git.Variants {
		if rel, ok := want[v.Term]; !ok || rel != v.Related {
			t.Errorf("git variant %+v", v)
		}
		if v.Term == "Bitbucket" && !v.InPosting {
			t.Errorf("Bitbucket is in the posting")
		}
	}
	// Bitbucket belongs to the Git group, already handled: no second card.
	if _, dup := byKey["Bitbucket"]; dup {
		t.Error("Bitbucket should be folded into the Git suggestion")
	}

	// Not in the CV at all: a real gap, not an alias.
	if _, ok := byKey["Kubernetes"]; ok {
		t.Error("Kubernetes is not in the CV; no alias should be suggested")
	}
	node, ok := byKey["Experiencia con Node.js"]
	if !ok || node.Have != "Node.js" || !strings.Contains(strings.Join(variantTerms(node), ","), "NodeJS") {
		t.Fatalf("node: %+v", node)
	}
	if _, ok := byKey["Inglés"]; ok {
		t.Error("Inglés has no alias group")
	}
}

func TestAliasesNothingToAdd(t *testing.T) {
	r := &Report{
		CVMarkdown: "Git, GitHub, GitLab, Bitbucket",
		Keywords:   []Keyword{{Keyword: "Git", Importance: "required", Status: "found"}},
	}
	if got := r.Aliases(); len(got) != 0 {
		t.Fatalf("expected none, got %+v", got)
	}
}

func TestAliasesFromSkill(t *testing.T) {
	r := &Report{
		CVMarkdown: "## Habilidades\n- Entity Framework, Kafka, RabbitMQ, React, Redis",
		Keywords: []Keyword{
			// Not in the dictionary: covered by the skill's names.
			{Keyword: "EF Core", Importance: "required", Status: "partial", Aliases: []string{"Entity Framework", "Entity Framework Core", "EFCore"}},
			{Keyword: "Apache Kafka", Importance: "preferred", Status: "partial", Aliases: []string{"Kafka"}},
			// Dictionary group plus an extra name from the skill; "Vue" is
			// another technology and must be dropped, the long one too.
			{Keyword: "React", Importance: "required", Status: "found", Aliases: []string{"React.js", "React 18", "Vue", "una librería de interfaces muy conocida"}},
			// Not in the CV: no names, even with aliases.
			{Keyword: "Elixir", Importance: "preferred", Status: "missing", Aliases: []string{"Elixir lang"}},
			// No aliases and no dictionary group: nothing.
			{Keyword: "Redis", Importance: "preferred", Status: "found"},
		},
	}
	byKey := map[string]AliasSuggestion{}
	for _, s := range r.Aliases() {
		byKey[s.Keyword] = s
	}
	ef, ok := byKey["EF Core"]
	if !ok || ef.Have != "Entity Framework" || strings.Join(variantTerms(ef), ",") != "EF Core,Entity Framework Core,EFCore" {
		t.Fatalf("ef: %+v", ef)
	}
	if !ef.Variants[0].InPosting || ef.Variants[0].Related {
		t.Errorf("EF Core is the posting's spelling: %+v", ef.Variants[0])
	}
	kafka, ok := byKey["Apache Kafka"]
	if !ok || kafka.Have != "Kafka" || strings.Join(variantTerms(kafka), ",") != "Apache Kafka" {
		t.Fatalf("kafka: %+v", kafka)
	}
	react := byKey["React"]
	got := strings.Join(variantTerms(react), ",")
	if got != "React.js,ReactJS,React 18" {
		t.Fatalf("react variants: %s", got)
	}
	if _, ok := byKey["Elixir"]; ok {
		t.Error("Elixir is not in the CV")
	}
	if _, ok := byKey["Redis"]; ok {
		t.Error("Redis has no other names")
	}
}

func TestParseKeepsKeywordAliases(t *testing.T) {
	r, err := Parse([]byte(`{"keywords":[{"keyword":"EF Core","importance":"required","status":"missing","evidence":"","suggestion":"x","aliases":["Entity Framework Core"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Keywords[0].Aliases) != 1 {
		t.Fatalf("%+v", r.Keywords[0])
	}
}
