// Package server provides HTTP request handlers and server components.
package server

import (
	"log"
	"net/http"

	"github.com/softcatala/recull-insults/internal/core"
)

// BasicPageHandler returns an HTTP handler function for rendering basic static pages.
// It takes a path and title, which are used to populate the PageData struct.
func BasicPageHandler(path, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		pageData := core.CreateStaticPageData(path, title)
		err := core.MainTemplate.Execute(w, pageData)
		if err != nil {
			log.Printf("Error executing template: %v", err)
		}
	}
}

// NotFoundHandler returns an HTTP handler that renders the 404 page.
func NotFoundHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		pageData := core.Create404PageData()
		err := core.MainTemplate.Execute(w, pageData)
		if err != nil {
			log.Printf("Error executing template: %v", err)
		}
	}
}
