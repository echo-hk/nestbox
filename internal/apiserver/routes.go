/*
Copyright 2026 The Nestbox Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package apiserver is nestbox-api, the only entry point for agents.
//
// It is stateless and may run with several replicas, so correctness must never depend on
// process memory. See section 5 of docs/modules.md.
//
// Planned files:
//
//	auth.go       API key check, puts the owner into the request context
//	claim.go      claim with optimistic locking
//	idempotency.go  Idempotency-Key support based on a Kubernetes Lease
//	lease.go      renew and release
//	exec.go       proxy to nestbox-runtime and stream the output
package apiserver

import (
	"net/http"

	"github.com/echo-hk/nestbox/internal/httpserver"
)

// NewMux registers every endpoint of the public HTTP API.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpserver.Healthz)

	// Control path: goes through the Kubernetes API server.
	mux.HandleFunc("POST /v1/sandboxes", httpserver.NotImplemented)
	mux.HandleFunc("GET /v1/sandboxes/{id}", httpserver.NotImplemented)
	mux.HandleFunc("POST /v1/sandboxes/{id}/renew", httpserver.NotImplemented)
	mux.HandleFunc("DELETE /v1/sandboxes/{id}", httpserver.NotImplemented)

	// Data path: goes straight to nestbox-runtime in the sandbox pod.
	mux.HandleFunc("POST /v1/sandboxes/{id}/exec", httpserver.NotImplemented)
	mux.HandleFunc("GET /v1/sandboxes/{id}/files", httpserver.NotImplemented)
	mux.HandleFunc("PUT /v1/sandboxes/{id}/files", httpserver.NotImplemented)
	mux.HandleFunc("POST /v1/sandboxes/{id}/sessions", httpserver.NotImplemented)
	return mux
}
