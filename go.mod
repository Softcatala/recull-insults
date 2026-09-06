module github.com/softcatala/recull-insults

go 1.25.0

require (
	// cmd/build-assets: JS/CSS bundling and minification
	github.com/evanw/esbuild v0.28.2
	// cmd/generate: Brotli compression
	github.com/molecule-man/go-brrr v1.0.1
	// cmd/generate: HTML minification
	github.com/tdewolff/minify/v2 v2.24.17
)

require (
	github.com/tdewolff/parse/v2 v2.8.16 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/tools v0.44.0 // indirect
)
