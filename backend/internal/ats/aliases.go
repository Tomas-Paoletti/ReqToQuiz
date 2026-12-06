package ats

import (
	"strings"
	"unicode"
)

// aliasGroup lists the names one technology is written with. Same are
// spellings of the very same thing (React, React.js, ReactJS); Related are
// products of the same family that imply it (GitHub implies Git) but are not
// interchangeable, so the candidate must confirm them.
type aliasGroup struct {
	Same    []string
	Related []string
}

var aliasGroups = []aliasGroup{
	{Same: []string{"Git"}, Related: []string{"GitHub", "GitLab", "Bitbucket"}},
	{Same: []string{"React", "React.js", "ReactJS"}, Related: []string{"React Native"}},
	{Same: []string{"Vue", "Vue.js", "VueJS"}, Related: []string{"Nuxt"}},
	{Same: []string{"Angular"}},
	{Same: []string{"AngularJS", "Angular.js"}},
	{Same: []string{"Next.js", "NextJS"}},
	{Same: []string{"Nuxt", "Nuxt.js", "NuxtJS"}},
	{Same: []string{"Svelte", "SvelteKit"}},
	{Same: []string{"Node.js", "NodeJS", "Node"}, Related: []string{"Express", "NestJS"}},
	{Same: []string{"Express", "Express.js", "ExpressJS"}},
	{Same: []string{"NestJS", "Nest.js"}},
	{Same: []string{"JavaScript", "JS"}},
	{Same: []string{"TypeScript", "TS"}},
	{Same: []string{"Go", "Golang"}},
	{Same: []string{"C#", "CSharp"}},
	{Same: []string{".NET", "dotnet"}, Related: []string{".NET Core", "ASP.NET"}},
	{Same: []string{"ASP.NET"}, Related: []string{"ASP.NET Core", "ASP.NET MVC"}},
	{Same: []string{"C++", "CPP"}},
	{Same: []string{"Python"}, Related: []string{"Django", "Flask", "FastAPI"}},
	{Same: []string{"Java"}, Related: []string{"Spring Boot"}},
	{Same: []string{"Spring Boot", "SpringBoot"}, Related: []string{"Spring Framework"}},
	{Same: []string{"PHP"}, Related: []string{"Laravel", "Symfony"}},
	{Same: []string{"Ruby on Rails", "Rails", "RoR"}},
	{Same: []string{"PostgreSQL", "Postgres"}},
	{Same: []string{"MySQL"}, Related: []string{"MariaDB"}},
	{Same: []string{"SQL Server", "MSSQL", "Microsoft SQL Server"}, Related: []string{"T-SQL"}},
	{Same: []string{"MongoDB", "Mongo"}},
	{Same: []string{"Elasticsearch", "Elastic Search"}},
	{Same: []string{"SQL"}, Related: []string{"PostgreSQL", "MySQL", "SQL Server", "Oracle"}},
	{Same: []string{"NoSQL"}, Related: []string{"MongoDB", "DynamoDB", "Redis", "Cassandra"}},
	{Same: []string{"Kubernetes", "K8s"}, Related: []string{"EKS", "AKS", "GKE", "OpenShift"}},
	{Same: []string{"Docker"}, Related: []string{"Docker Compose"}},
	{Same: []string{"AWS", "Amazon Web Services"}},
	{Same: []string{"GCP", "Google Cloud", "Google Cloud Platform"}},
	{Same: []string{"Azure", "Microsoft Azure"}},
	{Same: []string{"CI/CD", "CI / CD", "integración continua", "continuous integration"}, Related: []string{"GitHub Actions", "GitLab CI", "Jenkins", "Azure DevOps", "CircleCI"}},
	{Same: []string{"REST", "RESTful", "API REST", "REST API"}},
	{Same: []string{"GraphQL", "GQL"}},
	{Same: []string{"HTML", "HTML5"}},
	{Same: []string{"CSS", "CSS3"}, Related: []string{"Sass", "Tailwind CSS"}},
	{Same: []string{"Sass", "SCSS"}},
	{Same: []string{"Tailwind", "Tailwind CSS", "TailwindCSS"}},
	{Same: []string{"Redux", "Redux Toolkit"}},
	{Same: []string{"Jest"}, Related: []string{"Vitest"}},
	{Same: []string{"Machine Learning", "ML", "aprendizaje automático"}},
	{Same: []string{"Inteligencia Artificial", "IA", "AI"}},
	{Same: []string{"Scrum"}, Related: []string{"Agile", "Kanban"}},
	{Same: []string{"Agile", "metodologías ágiles", "ágil"}, Related: []string{"Scrum", "Kanban"}},
	{Same: []string{"Jira"}, Related: []string{"Confluence"}},
	{Same: []string{"Linux"}, Related: []string{"Ubuntu", "Debian", "CentOS", "RHEL"}},
	{Same: []string{"Terraform", "IaC", "Infrastructure as Code"}},
	{Same: []string{"UX/UI", "UI/UX"}},
	{Same: []string{"Power BI", "PowerBI"}},
	{Same: []string{"Excel", "Microsoft Excel", "MS Excel"}},
	{Same: []string{"Microservicios", "Microservices"}},
}

// AliasVariant is one name the CV could add.
type AliasVariant struct {
	Term string `json:"term"`
	// Related is true for a sibling product (GitHub for Git): add it only if
	// the candidate really used it. Spellings of the same thing are false.
	Related bool `json:"related"`
	// InPosting is true when the posting itself uses this name.
	InPosting bool `json:"inPosting"`
}

// AliasSuggestion proposes writing the other names of a technology the CV
// already shows, so an ATS search for any of them finds the CV.
type AliasSuggestion struct {
	Keyword  string         `json:"keyword"` // as the posting writes it
	Have     string         `json:"have"`    // the name the CV uses
	Variants []AliasVariant `json:"variants"`
}

// Aliases returns, for each keyword of the posting whose technology the CV
// mentions, the names of that technology the CV lacks. Names come from the
// built-in dictionary plus the ones the skill wrote in keywords[].aliases, so
// any technology is covered. Technologies the CV does not mention at all are
// real gaps and are left to the report: adding only their names would claim
// experience.
func (r *Report) Aliases() []AliasSuggestion {
	cv := r.CVMarkdown
	posting := make([]string, 0, len(r.Keywords))
	for _, k := range r.Keywords {
		posting = append(posting, k.Keyword)
	}
	inPosting := func(term string) bool {
		for _, p := range posting {
			if strings.EqualFold(p, term) || ContainsTerm(p, term) {
				return true
			}
		}
		return false
	}

	var out []AliasSuggestion
	used := map[string]bool{} // groups already handled, by first name
	seen := map[string]bool{} // terms already suggested
	for _, k := range r.Keywords {
		g := groupFor(k)
		if g == nil || used[strings.ToLower(g.Same[0])] {
			continue
		}
		used[strings.ToLower(g.Same[0])] = true
		have := firstIn(cv, g.Same)
		if have == "" {
			have = firstIn(cv, g.Related)
		}
		if have == "" {
			continue
		}
		s := AliasSuggestion{Keyword: k.Keyword, Have: have}
		add := func(term string, related bool) {
			key := strings.ToLower(term)
			if seen[key] || ContainsTerm(cv, term) {
				return
			}
			seen[key] = true
			s.Variants = append(s.Variants, AliasVariant{Term: term, Related: related, InPosting: inPosting(term)})
		}
		for _, t := range g.Same {
			add(t, false)
		}
		// GitHub in the CV implies Git, but Git does not imply GitHub: a
		// sibling product is offered only when the posting asks for it.
		for _, t := range g.Related {
			if inPosting(t) {
				add(t, true)
			}
		}
		if len(s.Variants) > 0 {
			out = append(out, s)
		}
	}
	return out
}

// groupFor merges the dictionary group of a keyword with the alternate
// names the skill gave for it. Skill names are kept only if they look like a
// name (short, one line) and are not a different known technology.
func groupFor(k Keyword) *aliasGroup {
	dict := findGroup(k.Keyword)
	var g aliasGroup
	if dict != nil {
		g.Same = append(g.Same, dict.Same...)
		g.Related = append(g.Related, dict.Related...)
	} else {
		g.Same = []string{strings.TrimSpace(k.Keyword)}
	}
	has := func(t string) bool {
		for _, x := range append(append([]string{}, g.Same...), g.Related...) {
			if strings.EqualFold(x, t) {
				return true
			}
		}
		return false
	}
	added := 0
	for _, a := range k.Aliases {
		a = strings.TrimSpace(a)
		if a == "" || added >= maxSkillAliases || len([]rune(a)) > 40 || strings.IndexFunc(a, unicode.IsControl) >= 0 ||
			len(strings.Fields(a)) > 4 || has(a) {
			continue
		}
		if other := findGroup(a); other != nil && other != dict {
			continue // another technology, not a name of this one
		}
		g.Same = append(g.Same, a)
		added++
	}
	if dict == nil && added == 0 {
		return nil
	}
	return &g
}

const maxSkillAliases = 6

// findGroup returns the group that has keyword as one of its names, or
// whose names the keyword contains ("Experiencia con React.js").
func findGroup(keyword string) *aliasGroup {
	for i := range aliasGroups {
		for _, t := range aliasGroups[i].Same {
			if strings.EqualFold(strings.TrimSpace(keyword), t) {
				return &aliasGroups[i]
			}
		}
	}
	for i := range aliasGroups {
		for _, t := range aliasGroups[i].Same {
			if len([]rune(t)) > 2 && ContainsTerm(keyword, t) {
				return &aliasGroups[i]
			}
		}
	}
	return nil
}

func firstIn(text string, terms []string) string {
	for _, t := range terms {
		if ContainsTerm(text, t) {
			return t
		}
	}
	return ""
}

// ContainsTerm reports whether text mentions term as a whole name: "React"
// is not found in "React Native" nor "React.js", ".NET" not in "ASP.NET",
// "JS" not in "Node.js". Names of two characters or less are matched with
// their exact case ("Go" but not "go", "IA" but not "ia").
func ContainsTerm(text, term string) bool {
	t := []rune(term)
	s := []rune(text)
	exact := len(t) <= 2
	for i := 0; i+len(t) <= len(s); i++ {
		if !runesEqual(s[i:i+len(t)], t, exact) {
			continue
		}
		if boundaryBefore(s, i) && boundaryAfter(s, i+len(t)) && !continuesName(s, i+len(t), term) {
			return true
		}
	}
	return false
}

func runesEqual(a, b []rune, exact bool) bool {
	for i := range a {
		if a[i] == b[i] || (!exact && unicode.ToLower(a[i]) == unicode.ToLower(b[i])) {
			continue
		}
		return false
	}
	return true
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func boundaryBefore(s []rune, i int) bool {
	if i == 0 {
		return true
	}
	p := s[i-1]
	if isWord(p) || p == '#' || p == '+' {
		return false
	}
	// "Node.js": "js" after a dot glued to a word is part of another name.
	if p == '.' && i >= 2 && isWord(s[i-2]) {
		return false
	}
	return true
}

func boundaryAfter(s []rune, j int) bool {
	if j >= len(s) {
		return true
	}
	n := s[j]
	if isWord(n) || n == '#' || n == '+' {
		return false
	}
	// "React.js": a dot followed by a letter continues the name.
	if n == '.' && j+1 < len(s) && unicode.IsLetter(s[j+1]) {
		return false
	}
	return true
}

// continuesName rejects a match that is the start of a longer known name,
// like "React" inside "React Native" or "Spring" inside "Spring Boot".
func continuesName(s []rune, j int, term string) bool {
	rest := strings.ToLower(string(s[j:]))
	for _, g := range aliasGroups {
		for _, list := range [][]string{g.Same, g.Related} {
			for _, name := range list {
				lname := strings.ToLower(name)
				lterm := strings.ToLower(term)
				if len(lname) > len(lterm) && strings.HasPrefix(lname, lterm+" ") && strings.HasPrefix(rest, lname[len(lterm):]) {
					end := j + len([]rune(name)) - len([]rune(term))
					if end >= len(s) || !isWord(s[end]) {
						return true
					}
				}
			}
		}
	}
	return false
}
