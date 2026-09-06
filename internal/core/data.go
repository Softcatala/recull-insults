// Package core provides types and functions for core application logic.
package core

import (
	"embed"
	"html/template"
)

// StaticPages contains the registry of static pages in the application.
var StaticPages = []struct {
	Path  string
	Title string
}{
	{"insults-i-frases-fetes", "Insults i frases fetes"},
	{"malnoms-i-dites-pobles", "Malnoms dels habitants dels pobles i refranys negatius"},
	{"bibliografia", "Bibliografia"},
	{"credits", "Crèdits"},
}

// MalnomsEntries contains all entries from the malnoms/gentilicis dictionary.
var MalnomsEntries []MalnomsEntry

// InsultsEntries contains all entries from the insults dictionary.
var InsultsEntries []InsultsEntry

// MainTemplate is the parsed HTML template.
var MainTemplate *template.Template

//go:embed templates/*
var templateFS embed.FS
