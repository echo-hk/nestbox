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

// Package sandboxruntime is nestbox-runtime, the small server inside every sandbox pod
// that starts and controls user processes.
//
// It shares a container with untrusted code, so it must never hold a secret.
// It does not depend on Kubernetes and can be developed and tested on any Linux machine.
// See section 6 of docs/modules.md.
//
// Planned files:
//
//	exec.go     start a command in its own process group and stream the output
//	token.go    verify the short-lived token signed by nestbox-api
//	files.go    read and write files below /workspace
//	session.go  keep the working directory and environment between commands
package sandboxruntime

import (
	"net/http"

	"github.com/echo-hk/nestbox/internal/httpserver"
)

// NewMux registers every endpoint of the runtime. Only nestbox-api may call them.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	// The readiness probe uses this endpoint, so a Ready sandbox can accept commands.
	mux.HandleFunc("GET /healthz", httpserver.Healthz)

	mux.HandleFunc("POST /v1/exec", httpserver.NotImplemented)
	mux.HandleFunc("GET /v1/files", httpserver.NotImplemented)
	mux.HandleFunc("PUT /v1/files", httpserver.NotImplemented)
	mux.HandleFunc("POST /v1/sessions", httpserver.NotImplemented)
	mux.HandleFunc("DELETE /v1/sessions/{id}", httpserver.NotImplemented)
	return mux
}
