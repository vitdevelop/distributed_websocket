package main

import (
	"context"
	"distributedwebsocket/app"
	"log"
	"log/slog"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const shutdownPeriod = 15 * time.Second

func main() {
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	wg := &sync.WaitGroup{}

	ctx, gracefulShutdown := context.WithCancel(context.WithValue(context.Background(), "wg", wg))
	srv, err := app.Init(ctx)
	if err != nil {
		log.Fatal(err)
	}

	<-sigCtx.Done()
	stop() // in case is Ctrl+c

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownPeriod)
	defer cancel()

	err = srv.Shutdown(shutdownCtx)
	gracefulShutdown()
	wg.Wait()
	if err != nil {
		slog.Error("Failed to gracefully shutdown server", "error", err)
		return
	}

	slog.Info("Server shutdown gracefully")
}
