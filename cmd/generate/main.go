// Package main implements the static site generator.
//
// The generator is responsible for the following:
//   - Loading dictionary data from JSON files.
//   - Parsing HTML templates for rendering web pages.
//   - Generating all static HTML pages.
//   - Minifying HTML and optionally precompressing HTML/CSS/JS/SVG files.
package main

import (
	"flag"
	"log"

	"github.com/softcatala/recull-insults/internal/core"
	"github.com/softcatala/recull-insults/internal/generator"
)

func main() {
	precompress := flag.Bool("precompress", true, "generate precompressed .gz and .br assets")
	flag.Parse()

	err := core.Init()
	if err != nil {
		log.Fatal(err)
	}

	err = generator.GenerateStaticSiteWithOptions(generator.Options{
		Precompress: *precompress,
	})
	if err != nil {
		log.Fatalf("Failed to generate static site: %v", err)
	}
}
