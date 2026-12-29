package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
)

const pageTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>{{.Title}}</title>
  <link rel="stylesheet" href="styles.css">
</head>
<body>
  <main>
    {{.Body}}
  </main>
</body>
</html>
`

type pageData struct {
	Title string
	Body  template.HTML
}

func convertMarkdown(inputPath, outputPath, title string) error {
	// Read the Markdown file
	mdBytes, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read markdown: %w", err)
	}

	// Convert Markdown to HTML
	var htmlBuf bytes.Buffer
	if err := goldmark.New().Convert(mdBytes, &htmlBuf); err != nil {
		return fmt.Errorf("convert markdown: %w", err)
	}

	// Parse HTML template
	tmpl, err := template.New("page").Parse(pageTemplate)
	if err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	// Prepare template data
	data := pageData{
		Title: title,
		Body:  template.HTML(htmlBuf.String()),
	}

	// Execute template
	var outBuf bytes.Buffer
	if err := tmpl.Execute(&outBuf, data); err != nil {
		return fmt.Errorf("execute template: %w", err)
	}

	// Create output directory if necessary
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	// Write HTML output
	if err := os.WriteFile(outputPath, outBuf.Bytes(), 0644); err != nil {
		return fmt.Errorf("write html: %w", err)
	}

	fmt.Printf("Converted: %s -> %s\n", inputPath, outputPath)

	return nil
}

func main() {

	// Check if the correct number of command-line arguments is provided
	if len(os.Args) < 3 || len(os.Args) > 4 {
		fmt.Fprintf(os.Stderr, "usage: %s <input.md> <output.html> [title]\n", os.Args[0])
		os.Exit(1)
	}

	// Get the input and output file paths from command-line arguments
	inputPath, outputPath := os.Args[1], os.Args[2]

	info, err := os.Stat(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "input error: %v\n", err)
		os.Exit(1)
	}

	// Single Markdown file
	if !info.IsDir() {
		title := inputPath
		if len(os.Args) > 3 {
			title = os.Args[3]
		}

		if err := convertMarkdown(inputPath, outputPath, title); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

		return
	}

	// Directory: recursively convert all Markdown files
	err = filepath.WalkDir(inputPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if strings.ToLower(filepath.Ext(path)) != ".md" {
			return nil
		}

		// Preserve directory structure
		relPath, err := filepath.Rel(inputPath, path)
		if err != nil {
			return err
		}

		// Change .md extension to .html
		relOutput := strings.TrimSuffix(relPath, filepath.Ext(relPath)) + ".html"
		htmlPath := filepath.Join(outputPath, relOutput)

		// Use filename as page title
		title := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))

		return convertMarkdown(path, htmlPath, title)
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "directory conversion error: %v\n", err)
		os.Exit(1)
	}
}
