// Command server is the composition root of the web application: it loads
// the configuration, builds the App (app.go), runs it until a signal
// arrives, and shuts it down.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	// main.go never logs: its messages go to stderr with fmt.
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Fatalf("loading .env: %v", err)
		}
		fmt.Fprintln(os.Stderr, "no .env file found, skipping it")
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	app, err := NewApp(ctx, cfg)
	if err != nil {
		stop()
		log.Fatalf("building app: %v", err)
	}

	err = app.Run(ctx)
	stop()
	app.Close() // before os.Exit, which would skip deferred calls

	if err != nil {
		fmt.Fprintf(os.Stderr, "application stopped: %v\n", err)
		os.Exit(1)
	}
}
