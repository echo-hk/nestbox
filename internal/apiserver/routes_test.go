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

package apiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// This checks routing only, so it stays valid once the handlers have real logic.
func TestRoutes(t *testing.T) {
	tests := []struct{ method, path, want string }{
		{http.MethodGet, "/healthz", "GET /healthz"},
		{http.MethodPost, "/v1/sandboxes", "POST /v1/sandboxes"},
		{http.MethodGet, "/v1/sandboxes/sb-1", "GET /v1/sandboxes/{id}"},
		{http.MethodPost, "/v1/sandboxes/sb-1/renew", "POST /v1/sandboxes/{id}/renew"},
		{http.MethodDelete, "/v1/sandboxes/sb-1", "DELETE /v1/sandboxes/{id}"},
		{http.MethodPost, "/v1/sandboxes/sb-1/exec", "POST /v1/sandboxes/{id}/exec"},
		{http.MethodGet, "/v1/sandboxes/sb-1/files?path=a.txt", "GET /v1/sandboxes/{id}/files"},
		{http.MethodPut, "/v1/sandboxes/sb-1/files?path=a.txt", "PUT /v1/sandboxes/{id}/files"},
		{http.MethodPost, "/v1/sandboxes/sb-1/sessions", "POST /v1/sandboxes/{id}/sessions"},
		{http.MethodGet, "/v1/unknown", ""},
		{http.MethodPatch, "/v1/sandboxes/sb-2", ""},
	}
	mux := NewMux()
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			_, got := mux.Handler(httptest.NewRequest(tt.method, tt.path, nil))
			if got != tt.want {
				t.Errorf("matched %q, want %q", got, tt.want)
			}
		})
	}
}
