package api

import (
	"embed"
	"io/fs"
)

//go:embed openapi.yaml
var files embed.FS

func OpenAPISpec() (fs.File, error) { return files.Open("openapi.yaml") }
