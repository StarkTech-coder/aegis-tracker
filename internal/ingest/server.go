package ingest

import (
	"aegis/pkg/aegis"
	"aegis-tracker/internal/model"
	"aegis-tracker/internal/store"
	"fmt"
	"log/slog"
	"os"
)

// IngestServer orchestrates network telemetry ingestion and memory persistence.
type IngestServer struct {
	engine *aegis.Server
	store  *store.MemoryStore
	logger *slog.Logger
}

// NewIngestServer instantiates and wires the Aegis Core Engine with local persistence handlers.
func NewIngestServer(addr string) (*IngestServer, error) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	memStore := store.NewMemoryStore()

	cfg := aegis.DefaultConfig()
	cfg.Address = addr

	server, err := aegis.NewServer(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize aegis core engine: %w", err)
	}

	srv := &IngestServer{
		engine: server,
		store:  memStore,
		logger: logger,
	}

	// Register IngestServer as the active Aegis SDK PacketHandler
	srv.engine.SetHandler(srv)

	return srv, nil
}

// HandlePacket satisfies the aegis.PacketHandler interface contract.
func (s *IngestServer) HandlePacket(payload []byte) error {
	return s.ProcessPayload(payload)
}

// ProcessPayload parses the incoming raw telemetry byte stream and persists it to the memory store.
func (s *IngestServer) ProcessPayload(payload []byte) error {
	telemetry, err := model.ParseTelemetry(payload)
	if err != nil {
		return err
	}
	s.store.Save(telemetry)
	return nil
}

// Start launches the underlying network engine worker loops.
func (s *IngestServer) Start() error {
	s.logger.Info("Starting Aegis Tracker Ingest Engine with Active MemoryStore...")
	return s.engine.Start()
}

// Stop initiates graceful shutdown sequence across network and storage layers.
func (s *IngestServer) Stop() error {
	s.logger.Info("Shutting down Aegis Tracker Ingest Engine...")
	return s.engine.Stop()
}