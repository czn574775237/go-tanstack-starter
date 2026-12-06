// Command app serves the JSON API and the embedded SPA on one port.
//
// GOTOOLCHAIN=auto is required on Go 1.26 hosts because go.mod targets Go
// 1.27 (the minimum for go.laravel.com v0.1.1).
package main

import (
	laravel "go.laravel.com"

	"go-tanstack-starter.local/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options(ClientFiles()))
}
