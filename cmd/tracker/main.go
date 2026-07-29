package main

import (
	"aegis-tracker/internal/ingest"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	srv, err := ingest.NewIngestServer("127.0.0.1:9090")
	if err != nil {
		log.Fatalf("[-] Critical: Failed to initialize Ingest Server: %v", err)
	}

	go func() {
		if err := srv.Start(); err != nil {
			log.Printf("[-] Server runtime warning/failure: %v", err)
		}
	}()

	// Capture interrupt signals for graceful shutdown (Ctrl+C / SIGTERM)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("[+] Shutdown signal received, terminating resources...")
	if err := srv.Stop(); err != nil {
		log.Printf("[-] Error during graceful stop: %v", err)
	}
}
