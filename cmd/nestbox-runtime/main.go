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

// Command nestbox-runtime runs inside every sandbox pod and executes user commands.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/echo-hk/nestbox/internal/httpserver"
	"github.com/echo-hk/nestbox/internal/sandboxruntime"
)

func main() {
	// Loopback by default. The sandbox pod template must set an address that nestbox-api can reach.
	addr := flag.String("listen-address", "127.0.0.1:8090", "Address to listen on.")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("starting nestbox-runtime", "address", *addr)
	if err := httpserver.Run(ctx, *addr, sandboxruntime.NewMux()); err != nil {
		log.Error("nestbox-runtime failed", "error", err)
		os.Exit(1)
	}
}
