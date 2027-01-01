package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/simonhauck/keycloak-outline-group-sync/internal/app"
)

func main() {
	once := flag.Bool("once", false, "perform a single Sync Run and exit")
	healthcheck := flag.Bool("healthcheck", false, "exit 0 if the last Sync Run of the running service succeeded, 1 otherwise")
	flag.Parse()

	if *healthcheck {
		if err := app.CheckHealth(); err != nil {
			fmt.Println("unhealthy:", err)
			os.Exit(1)
		}
		fmt.Println("healthy")
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	if *once {
		err = app.RunOnce(ctx)
	} else {
		err = app.Run(ctx)
	}
	if err != nil {
		slog.Error("sync service failed", "error", err)
		os.Exit(1)
	}
}
