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

// Command nestbox-api serves the public HTTP API.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/echo-hk/nestbox/internal/apiserver"
	"github.com/echo-hk/nestbox/internal/httpserver"
)

func main() {
	// Loopback by default, so that a local run is never reachable from outside.
	addr := flag.String("listen-address", "127.0.0.1:8080", "Address to listen on.")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("starting nestbox-api", "address", *addr)
	if err := httpserver.Run(ctx, *addr, apiserver.NewMux()); err != nil {
		log.Error("nestbox-api failed", "error", err)
		os.Exit(1)
	}
}
