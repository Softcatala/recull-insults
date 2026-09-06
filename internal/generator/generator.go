// Package generator implements the static site generation logic.
package generator

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	brotli "github.com/molecule-man/go-brrr"
	"github.com/softcatala/recull-insults/internal/core"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
)

const (
	outputDir = "build"
)

// Options controls how the static site is generated.
type Options struct {
	Precompress bool
}

// GenerateStaticSite generates all static HTML files for the dictionary website.
func GenerateStaticSite() error {
	return GenerateStaticSiteWithOptions(Options{
		Precompress: true,
	})
}

// GenerateStaticSiteWithOptions generates all static HTML files for the
// dictionary website using the provided options.
func GenerateStaticSiteWithOptions(options Options) error {
	log.Println("Starting static site generation...")

	err := os.RemoveAll(outputDir)
	if err != nil {
		return fmt.Errorf("failed to remove old output directory: %w", err)
	}

	err = os.MkdirAll(outputDir, 0o755)
	if err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	log.Println("Generating home page...")
	err = generateHomePage()
	if err != nil {
		return fmt.Errorf("failed to generate home page: %w", err)
	}

	log.Println("Generating static pages...")
	err = generateStaticPages()
	if err != nil {
		return fmt.Errorf("failed to generate static pages: %w", err)
	}

	log.Println("Generating 404 page...")
	err = generate404Page()
	if err != nil {
		return fmt.Errorf("failed to generate 404 page: %w", err)
	}

	log.Println("Copying assets...")
	err = os.CopyFS(outputDir, os.DirFS("public"))
	if err != nil {
		return fmt.Errorf("failed to copy assets: %w", err)
	}

	if options.Precompress {
		log.Println("Compressing files...")
		err = compressFiles()
		if err != nil {
			return fmt.Errorf("failed to compress files: %w", err)
		}
	} else {
		log.Println("Skipping precompression.")
	}

	log.Println("Static site generation completed successfully.")
	log.Printf("Output directory: %s\n", outputDir)
	return nil
}

// generateHomePage generates the homepage (index.html).
func generateHomePage() error {
	pageData := core.CreateHomePageData()
	return writeHTMLFile("index.html", pageData)
}

// generateStaticPages generates static pages as flat files.
func generateStaticPages() error {
	for _, page := range core.StaticPages {
		pageData := core.CreateStaticPageData(page.Path, page.Title)

		outputPath := page.Path + ".html"
		err := writeHTMLFile(outputPath, pageData)
		if err != nil {
			return fmt.Errorf("failed to generate page %s: %w", page.Path, err)
		}
	}

	return nil
}

// generate404Page generates the 404 error page.
func generate404Page() error {
	pageData := core.Create404PageData()
	return writeHTMLFile("404.html", pageData)
}

// writeHTMLFile writes a rendered HTML page to the output directory.
func writeHTMLFile(relativePath string, data core.PageData) error {
	fullPath := filepath.Join(outputDir, relativePath)
	err := os.MkdirAll(filepath.Dir(fullPath), 0o755)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	err = core.MainTemplate.Execute(&buf, data)
	if err != nil {
		return err
	}

	m := minify.New()
	htmlMinifier := &html.Minifier{
		KeepDocumentTags: true,
		KeepEndTags:      true,
	}
	m.AddFunc("application/javascript", js.Minify)
	m.AddFunc("text/javascript", js.Minify)
	m.AddFunc("text/html", htmlMinifier.Minify)
	minifiedBytes, err := m.Bytes("text/html", buf.Bytes())
	if err != nil {
		log.Printf("warning: could not minify %s: %v. Original content will be used.", relativePath, err)
		minifiedBytes = buf.Bytes()
	}

	err = os.WriteFile(fullPath, minifiedBytes, 0o644)
	if err != nil {
		return err
	}

	return nil
}

// compressFiles creates pre-compressed .gz and .br versions of compressible assets.
func compressFiles() error {
	var count int
	err := filepath.WalkDir(outputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !shouldCompress(path) {
			return nil
		}

		err = compressFile(path)
		if err != nil {
			return err
		}

		count++
		return nil
	})
	if err != nil {
		return err
	}

	log.Printf("  Compressed %d files\n", count)
	return nil
}

// compressFile reads a file and creates its .gz and .br versions.
func compressFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", path, err)
	}

	err = compressFileGzip(path, content)
	if err != nil {
		return fmt.Errorf("failed to gzip %s: %w", path, err)
	}

	err = compressFileBrotli(path, content)
	if err != nil {
		return fmt.Errorf("failed to brotli %s: %w", path, err)
	}

	return nil
}

// shouldCompress returns true if the file should be compressed based on its extension.
func shouldCompress(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".css", ".js", ".svg", ".html":
		return true
	default:
		return false
	}
}

// compressFileGzip creates a pre-compressed .gz version of the given file.
func compressFileGzip(filePath string, content []byte) (err error) {
	gzPath := filePath + ".gz"
	file, err := os.Create(gzPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer func() {
		cerr := file.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close file: %w", cerr)
		}
	}()

	gzWriter, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return fmt.Errorf("failed to create writer: %w", err)
	}

	_, err = gzWriter.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write content: %w", err)
	}

	err = gzWriter.Close()
	if err != nil {
		return fmt.Errorf("failed to close gzip writer: %w", err)
	}

	return nil
}

// compressFileBrotli creates a pre-compressed .br version of the given file.
func compressFileBrotli(filePath string, content []byte) (err error) {
	brPath := filePath + ".br"
	file, err := os.Create(brPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}

	defer func() {
		cerr := file.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close file: %w", cerr)
		}
	}()

	brWriter, err := brotli.NewWriter(file, brotli.BestCompression)
	if err != nil {
		return fmt.Errorf("failed to create writer: %w", err)
	}

	defer func() {
		cerr := brWriter.Close()
		if cerr != nil && err == nil {
			err = fmt.Errorf("failed to close writer: %w", cerr)
		}
	}()

	_, err = brWriter.Write(content)
	if err != nil {
		return fmt.Errorf("failed to write content: %w", err)
	}

	return nil
}
