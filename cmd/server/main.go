package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	redispkg "saijj.redispubsubchat/internals/redis"
	"saijj.redispubsubchat/internals/ws"
)

var httpAddr = ":8082"

func main() {
	hub := ws.NewHub()
	go hub.Start()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rps := redispkg.NewRedisPubSub("localhost:6379", hub)
	go rps.Subscribe(ctx)

	r := chi.NewRouter()

	wsHandler := ws.NewWSHandler(hub, rps.Publish)
	r.Get("/ws", wsHandler.HandleWS)

	// API routes
	r.Route("/v1", func(r chi.Router) {
		//	r.Post(pattern string, h http.HandlerFunc)
	})

	server := &http.Server{
		Addr:         httpAddr,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Server listening on %s", httpAddr)
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Printf("Error starting the server: %v", err)
	case sig := <-shutdown:
		log.Printf("Server is shutting down due to %v signal", sig)
		cancel() // cancela el contexto del subscriber de Redis
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Could not stop the server gracefully: %v", err)
			server.Close()
		}
	}
}
