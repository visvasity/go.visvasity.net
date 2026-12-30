// Copyright (c) 2026 Visvasity LLC

package main

import (
	"html/template"
	"io"
)

// pageTemplate is the page for one import path. Every page carries the same
// go-import tag, which maps the whole importPrefix to the repository root, so
// that the go command finds each module in the directory that matches the
// rest of its path. Browsers are sent to the package's documentation.
var pageTemplate = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="go-import" content="{{.Prefix}} git {{.Repo}}">
<meta name="go-source" content="{{.Prefix}} {{.Repo}} {{.Repo}}/tree/{{.Branch}}{/dir} {{.Repo}}/blob/{{.Branch}}{/dir}/{file}#L{line}">
<meta http-equiv="refresh" content="0; url={{.Doc}}">
<title>{{.ImportPath}}</title>
</head>
<body>
<a href="{{.Doc}}">{{.ImportPath}}</a>
</body>
</html>
`))

// writePage writes the page for the path p below importPrefix.
func writePage(w io.Writer, p, repo, branch string) error {
	importPath := importPrefix
	if p != "" {
		importPath += "/" + p
	}
	return pageTemplate.Execute(w, map[string]string{
		"Prefix":     importPrefix,
		"Repo":       repo,
		"Branch":     branch,
		"ImportPath": importPath,
		"Doc":        "https://pkg.go.dev/" + importPath,
	})
}
