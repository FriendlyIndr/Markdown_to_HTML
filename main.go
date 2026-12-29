package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"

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

func main() {

	// Check if the correct number of command-line arguments is provided
	if len(os.Args) < 3 || len(os.Args) > 4 {
		fmt.Fprintf(os.Stderr, "usage: %s <input.md> <output.html> [title]\n", os.Args[0])
		os.Exit(1)
	}

	// Get the input and output file paths from command-line arguments
	inputPath, outputPath := os.Args[1], os.Args[2]

	// Use the input file name as the default title if no title is provided
	title := inputPath
	if len(os.Args) > 3 {
		title = os.Args[3]
	}

	// Read the Markdown file
	mdBytes, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read markdown: %v\n", err)
		os.Exit(1)
	}

	// Convert Markdown to HTML using Goldmark
	var htmlBuf bytes.Buffer
	if err := goldmark.New().Convert(mdBytes, &htmlBuf); err != nil {
		fmt.Fprintf(os.Stderr, "convert markdown: %v\n", err)
		os.Exit(1)
	}

	// Create and parse the HTML template
	tmpl, err := template.New("page").Parse(pageTemplate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse template: %v\n", err)
		os.Exit(1)
	}

	// Prepare the data for the template and execute it
	var outBuf bytes.Buffer
	// Create a pageData struct with the title and converted HTML body
	data := pageData{
		Title: title,
		Body:  template.HTML(htmlBuf.String()),
	}
	// Execute the template with the provided data and write the output to a buffer
	if err := tmpl.Execute(&outBuf, data); err != nil {
		fmt.Fprintf(os.Stderr, "execute template: %v\n", err)
		os.Exit(1)
	}

	// Write the final HTML output to the specified output file
	if err := os.WriteFile(outputPath, outBuf.Bytes(), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write html: %v\n", err)
		os.Exit(1)
	}
}
