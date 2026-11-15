// Package main implements a web server.
//
// The server is responsible for the following:
//   - Loading dictionary data from JSON files.
//   - Parsing HTML templates for rendering web pages.
//   - Handling HTTP requests.
//   - Serving static assets such as CSS, JavaScript, and images.
//
// Note: Autocomplete/search functionality is implemented client-side in JavaScript.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/softcatala/recull-insults/internal/core"
	"github.com/softcatala/recull-insults/internal/server"
)

func main() {
	err := core.Init()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	// /{$} matches only the root; plain "/" would catch every unmatched path.
	mux.HandleFunc("GET /{$}", server.BasicPageHandler("introduccio", "Recull d'insults"))
	for _, page := range core.StaticPages {
		mux.HandleFunc("GET /"+page.Path, server.BasicPageHandler(page.Path, page.Title))
	}

	mux.Handle("GET /css/", http.StripPrefix("/css/", http.FileServerFS(os.DirFS("public/css"))))
	mux.Handle("GET /js/", http.StripPrefix("/js/", http.FileServerFS(os.DirFS("public/js"))))
	mux.Handle("GET /img/", http.StripPrefix("/img/", http.FileServerFS(os.DirFS("public/img"))))
	mux.Handle("GET /favicon.svg", http.FileServerFS(os.DirFS("public")))
	mux.Handle("GET /robots.txt", http.FileServerFS(os.DirFS("public")))

	// ServeMux's default 404 is plain text; wrap it so unknown routes get the HTML page.
	notFound := server.NotFoundHandler()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, pattern := mux.Handler(r)
		if pattern == "" {
			notFound.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})

	serverAddress := core.GetServerAddress()
	httpServer := &http.Server{
		Addr:    serverAddress,
		Handler: handler,
	}
	log.Println("Server started at", serverAddress)
	log.Fatal(httpServer.ListenAndServe())
}
