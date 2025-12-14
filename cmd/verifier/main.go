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

	"github.com/naugustin/unlinkability/pkg/verifier"
)

func main() {
	// Command-line flags
	var (
		port             = flag.Int("port", 8081, "HTTP server port")
		verifierID       = flag.String("verifier-id", "default-verifier", "Unique identifier for this verifier")
		challengeTimeout = flag.Duration("challenge-timeout", 5*time.Minute, "Challenge expiration timeout")
	)
	flag.Parse()

	// Create the verifier server
	server := verifier.NewServer(*verifierID, *challengeTimeout)

	// Setup HTTP server with timeouts
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      server,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("🔍 Verifier service starting on port %d\n", *port)
		log.Printf("   Verifier ID: %s\n", *verifierID)
		log.Printf("   Challenge timeout: %v\n", *challengeTimeout)
		log.Printf("   Endpoints:")
		log.Printf("     POST   /api/v1/presentations/challenge")
		log.Printf("     POST   /api/v1/presentations/verify")
		log.Printf("     GET    /api/v1/verifier-id")
		log.Printf("     GET    /health")

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Setup graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("\n🛑 Shutting down verifier service...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}

	log.Println("✅ Verifier service stopped")
}
