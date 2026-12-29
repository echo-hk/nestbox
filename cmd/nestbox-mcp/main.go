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

// Command nestbox-mcp exposes Nestbox to MCP clients over stdio.
package main

import (
	"fmt"
	"os"
)

func main() {
	// Stdout is reserved for MCP messages, so everything else goes to stderr.
	fmt.Fprintln(os.Stderr, "nestbox-mcp is not implemented yet, see section 8 of docs/modules.md")
	os.Exit(1)
}
