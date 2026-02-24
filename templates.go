package main

import (
	"html/template"
	"path/filepath"
)

func parseTemplates() (*template.Template, error) {
	pattern := filepath.Join("templates", "*.html")
	return template.ParseGlob(pattern)
}
