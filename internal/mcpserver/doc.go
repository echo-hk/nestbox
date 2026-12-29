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

// Package mcpserver exposes the nestbox-api endpoints as MCP tools.
//
// It is a thin adapter: it talks to nestbox-api with the user's own API key and has no
// Kubernetes access. Tools take sandbox_id as a normal argument, because MCP has no
// protocol-level session since revision 2026-07-28. See section 8 of docs/modules.md.
package mcpserver
