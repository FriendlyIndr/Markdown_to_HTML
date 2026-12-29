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
	if len(os.Args) < 3 || len(os.Args) > 4 {
		fmt.Fprintf(os.Stderr, "usage: %s <input.md> <output.html> [title]\n", os.Args[0])
		os.Exit(1)
	}

	inputPath, outputPath := os.Args[1], os.Args[2]

	title := inputPath
	if len(os.Args) > 3 {
		title = os.Args[3]
	}

	mdBytes, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read markdown: %v\n", err)
		os.Exit(1)
	}

	var htmlBuf bytes.Buffer
	if err := goldmark.New().Convert(mdBytes, &htmlBuf); err != nil {
		fmt.Fprintf(os.Stderr, "convert markdown: %v\n", err)
		os.Exit(1)
	}

	tmpl, err := template.New("page").Parse(pageTemplate)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse template: %v\n", err)
		os.Exit(1)
	}

	var outBuf bytes.Buffer
	data := pageData{
		Title: title,
		Body:  template.HTML(htmlBuf.String()),
	}
	if err := tmpl.Execute(&outBuf, data); err != nil {
		fmt.Fprintf(os.Stderr, "execute template: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outputPath, outBuf.Bytes(), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write html: %v\n", err)
		os.Exit(1)
	}
}
