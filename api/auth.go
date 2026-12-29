package main

import (
	"net/http"
	"os"
)

// DefaultToken is the shared token baked into the local training build so the
// bundled UI works on a fresh checkout without any setup step.
const DefaultToken = "localbench-dev-token-001"

func bearerToken() string {
	if t := os.Getenv("AUTH_TOKEN"); t != "" {
		return t
	}
	return DefaultToken
}

// checkAuth reports whether the request carries the shared training token.
// Report-download links are plain <a href> tags in the bundled UI, so the
// query-parameter fallback keeps those links working too.
func checkAuth(r *http.Request, want string) bool {
	if r.Header.Get("Authorization") == "Bearer "+want {
		return true
	}
	return r.URL.Query().Get("token") == want
}
