package ingest

import (
	"aegis/pkg/aegis"
	"aegis-tracker/internal/model"
	"aegis-tracker/internal/store"
	"fmt"
	"log/slog"
	"os"
)

type IngestServer struct {
	engine *aegis.Server
	store  *store.MemoryStore
	logger *slog.Logger
}

func NewIngestServer(addr string) (*IngestServer, error) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	memStore := store.NewMemoryStore()

	cfg := aegis.DefaultConfig()
	cfg.Address = addr

	server, err := aegis.NewServer(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize aegis core engine: %w", err)
	}

	return &IngestServer{
		engine: server,
		store:  memStore,
		logger: logger,
	}, nil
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

func (s *IngestServer) Start() error {
	s.logger.Info("Starting Aegis Tracker Ingest Engine with Active MemoryStore...")
	return s.engine.Start()
}

func (s *IngestServer) Stop() error {
	s.logger.Info("Shutting down Aegis Tracker Ingest Engine...")
	return s.engine.Stop()
}