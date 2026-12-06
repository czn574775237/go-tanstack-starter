package main

import (
	"embed"
	"io/fs"
)

// clientFiles is the Go-side copy of the frontend's web/dist/client output.
// The deploy slice copies web/dist/client to dist/client before building, so
// one binary serves both the API and the SPA without a second port.
//
// GOTOOLCHAIN=auto is required on Go 1.26 hosts; see main.go.
//
//go:embed all:dist/client
var clientFiles embed.FS

// ClientFiles returns the embedded SPA root, independent of its embed prefix.
func ClientFiles() fs.FS {
	sub, err := fs.Sub(clientFiles, "dist/client")
	if err != nil {
		panic(err) // the embedded directory is fixed at compile time
	}

	return sub
}
