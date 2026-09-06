package core

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"strings"
)

// GetServerAddress returns the server address from the PORT env variable.
func GetServerAddress() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	return ":" + port
}

// Init loads all application data and initializes templates.
// This function should be called once at startup by both the server and generator.
func Init() error {
	if err := loadMalnomsData("data/gentilicis.json"); err != nil {
		return fmt.Errorf("failed to load malnoms data: %w", err)
	}

	if err := loadInsultsData("data/insults.json"); err != nil {
		return fmt.Errorf("failed to load insults data: %w", err)
	}

	funcMap := template.FuncMap{
		"paren":   wrapGroups,
		"bracket": wrapBrackets,
	}
	var err error
	MainTemplate, err = template.New("main.html").Funcs(funcMap).ParseFS(templateFS, "templates/*.html", "templates/partials/*.html")
	if err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}

	return nil
}

// loadMalnomsData loads the gentilicis JSON file into MalnomsEntries.
func loadMalnomsData(filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", filePath, err)
	}
	defer func() { _ = f.Close() }()

	var data struct {
		Entries []MalnomsEntry `json:"entries"`
	}
	if err := json.NewDecoder(f).Decode(&data); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	MalnomsEntries = data.Entries
	return nil
}

// CreateHomePageData creates a fully populated PageData struct for the homepage.
func CreateHomePageData() PageData {
	return PageData{
		PlainTextTitle: "Recull d'insults",
		PageType:       "introduccio",
	}
}

// CreateStaticPageData creates a fully populated PageData struct for a static page.
func CreateStaticPageData(path, title string) PageData {
	data := PageData{
		PlainTextTitle: title,
		PageType:       path,
	}

	if path == "malnoms-i-dites-pobles" {
		data.MalnomsEntries = MalnomsEntries
	}

	if path == "insults-i-frases-fetes" {
		data.InsultsEntries = InsultsEntries
	}

	return data
}

// loadInsultsData loads the insults JSON file into InsultsEntries.
func loadInsultsData(filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", filePath, err)
	}
	defer func() { _ = f.Close() }()

	var data struct {
		Entries []InsultsEntry `json:"entries"`
	}
	if err := json.NewDecoder(f).Decode(&data); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	typeByName := make(map[string]string, len(data.Entries))
	for _, e := range data.Entries {
		typeByName[e.Name] = e.Type
	}

	for i := range data.Entries {
		e := &data.Entries[i]
		switch e.Type {
		case "section":
			e.Level = 1
		case "subsection":
			e.Level = 2
		default:
			if typeByName[e.Parent] == "subsection" {
				e.Level = 3
			} else {
				e.Level = 4
			}
		}
	}

	InsultsEntries = data.Entries
	return nil
}

// wrapBrackets wraps balanced square brackets in a span for styling.
func wrapBrackets(s string) template.HTML {
	return wrapBalanced(s, false)
}

// wrapGroups wraps balanced parentheses and square brackets in a span for styling.
func wrapGroups(s string) template.HTML {
	return wrapBalanced(s, true)
}

// wrapBalanced wraps balanced delimiter pairs in <span class="paren">.
// When includeParens is true, both () and [] are wrapped; otherwise only [].
func wrapBalanced(s string, includeParens bool) template.HTML {
	escaped := template.HTMLEscapeString(s)
	runes := []rune(escaped)
	var b strings.Builder
	i := 0
	for i < len(runes) {
		ch := runes[i]
		var closeRune rune
		switch {
		case includeParens && ch == '(':
			closeRune = ')'
		case ch == '[':
			closeRune = ']'
		}
		if closeRune != 0 {
			depth, j := 1, i+1
			for j < len(runes) && depth > 0 {
				switch runes[j] {
				case ch:
					depth++
				case closeRune:
					depth--
				}
				j++
			}
			b.WriteString(`<span class="paren">`)
			b.WriteString(string(runes[i:j]))
			b.WriteString(`</span>`)
			i = j
		} else {
			b.WriteRune(ch)
			i++
		}
	}
	return template.HTML(b.String())
}

// Create404PageData creates a fully populated PageData struct for the 404 error page.
func Create404PageData() PageData {
	return PageData{
		PlainTextTitle: "No s'ha trobat",
		PageType:       "404",
	}
}
