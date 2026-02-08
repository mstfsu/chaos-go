package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chaos-go/chaos"
)

func main() {
	var (
		port         = flag.Int("port", 8080, "HTTP server port")
		chaosEnabled = flag.Bool("chaos-enabled", false, "Enable chaos injection at startup")
	)
	flag.Parse()

	config := chaos.NewConfig()
	config.SetEnabled(*chaosEnabled)

	chaosMiddleware := chaos.NewMiddleware(config)
	adminHandlers := chaos.NewAdminHandlers(config)

	mux := http.NewServeMux()

	adminHandlers.RegisterRoutes(mux)
	mux.HandleFunc("/hello", handleHello)

	handler := chaosMiddleware.Handler(mux)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Chaos Engineering Server starting on port %d", *port)
		log.Printf("Chaos injection: %v", *chaosEnabled)
		log.Printf("Available endpoints:")
		log.Printf("   Application:")
		log.Printf("     GET  http://localhost:%d/hello", *port)
		log.Printf("   Chaos Admin API:")
		log.Printf("     POST http://localhost:%d/chaos/enable", *port)
		log.Printf("     POST http://localhost:%d/chaos/disable", *port)
		log.Printf("     POST http://localhost:%d/chaos/config", *port)
		log.Printf("     GET  http://localhost:%d/chaos/status", *port)
		log.Printf("\nPress Ctrl+C to stop the server\n")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	<-shutdown

	log.Println("\nShutdown signal received, gracefully stopping server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Server stopped gracefully")
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message": "Hello, %s!", "timestamp": "%s"}`,
		name, time.Now().Format(time.RFC3339))
}
