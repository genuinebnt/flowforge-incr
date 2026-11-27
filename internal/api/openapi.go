package api

import (
	_ "embed"
	"net/http"
)

// The description is compiled into the binary, so it always matches the
// version that serves it.
//
//go:embed openapi.json
var openAPI []byte

func serveOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(openAPI)
}
