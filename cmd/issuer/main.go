package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/naugustin/unlinkability/pkg/issuer"
)

var (
	port         = flag.String("port", "8080", "HTTP server port")
	issuerID     = flag.String("issuer-id", "default-issuer", "Issuer identifier")
	messageCount = flag.Int("messages", 20, "Maximum number of messages for BBS+ signature")
)

func main() {
	flag.Parse()

	// Generate or load keypair (for now, generate on startup)
	log.Printf("Generating BBS+ keypair for %d messages...", *messageCount)
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(*messageCount)
	if err != nil {
		log.Fatalf("Failed to generate keypair: %v", err)
	}
	log.Printf("Keypair generated successfully")

	// Create issuer server
	server := issuer.NewServer(keypair, *issuerID)

	// Setup HTTP server
	httpServer := &http.Server{
		Addr:         ":" + *port,
		Handler:      server,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting issuer service on port %s", *port)
		log.Printf("Issuer ID: %s", *issuerID)
		log.Printf("\nEndpoints:")
		log.Printf("  POST   /api/v1/credentials/issue - Issue a new credential")
		log.Printf("  GET    /api/v1/public-key        - Get issuer's public key")
		log.Printf("  GET    /health                   - Health check")

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with 30 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
