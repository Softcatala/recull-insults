package core

// MalnomsEntry represents a single entry in the malnoms/gentilicis dictionary.
type MalnomsEntry struct {
	Name        string   `json:"name"`
	Parent      string   `json:"parent"`
	Malnoms     []string `json:"malnoms (gentilici)"`
	MalnomsPobl []string `json:"malnoms (població)"`
	Dites       []string `json:"dites"`
	Notes       []string `json:"notes"`
}

// InsultsEntry represents a single entry in the insults dictionary.
type InsultsEntry struct {
	Name           string   `json:"name"`
	Type           string   `json:"type"`
	Parent         string   `json:"parent"`
	Level          int      `json:"-"` // computed: 1=section, 2=subsection, 3=lemma, 4=sub-lemma
	Mots           []string `json:"mots"`
	FrasesFetes    []string `json:"frases fetes"`
	Locucions      []string `json:"locucions"`
	Refranys       []string `json:"refranys"`
	Adjectius      []string `json:"adjectius sovint usats en frases fetes amb el verb anar (o estar)"`
	FrasesAgafar   []string `json:"frases fetes amb el verb agafar"`
	MotsILocucions []string `json:"mots i locucions"`
}

// PageData represents the data for rendering a page
type PageData struct {
	// AssetVersion is the build date used to invalidate cached assets.
	AssetVersion string

	// PlainTextTitle is used for rendering the page title in the <title> tag.
	PlainTextTitle string

	// PageType indicates the type of page being rendered
	PageType string

	// Used in malnoms page
	MalnomsEntries []MalnomsEntry

	// Used in insults page
	InsultsEntries []InsultsEntry
}
