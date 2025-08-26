package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sitaram/go-task-queue/internal/httpapi"
	"github.com/sitaram/go-task-queue/internal/queue"
	"github.com/sitaram/go-task-queue/internal/store"
	"github.com/sitaram/go-task-queue/internal/worker"
)

func main() {
	// deps
	mem := store.NewMemory()
	q := queue.New(1024)

	// worker pool
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool := worker.NewPool(4)
	pool.Start(ctx, q, mem)

	// http server
	mux := httpapi.Router(httpapi.Deps{Queue: q, Store: mem})
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// start
	go func() {
		log.Println("listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")

	shCtx, shCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shCancel()
	_ = srv.Shutdown(shCtx)
	cancel() // stop workers
	log.Println("bye")
}
