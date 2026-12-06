package main

import (
	"io/fs"
	"testing"
)

// The SPA's fallback shell starts with an underscore, which Go's plain
// directory embed pattern excludes. all: keeps it in the binary.
func TestClientFilesIncludesShell(t *testing.T) {
	files := ClientFiles()
	shell, err := fs.ReadFile(files, "_shell.html")
	if err != nil {
		t.Fatalf("read _shell.html from embedded client: %v", err)
	}
	if len(shell) == 0 {
		t.Fatal("_shell.html is embedded but empty")
	}
	if _, err := fs.ReadFile(files, "index.html"); err != nil {
		t.Fatalf("read index.html from embedded client: %v", err)
	}
}
