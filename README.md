# 🛡️ Aegis Tracker — Enterprise Telemetry Ingestion Engine

Aegis Tracker is an ultra-high-performance, Go-based telemetry ingestion platform engineered to process millisecond-level telemetry streams originating from high-density edge networks (UAVs, IoT fleets, and Autonomous Systems).

---

## 🚀 Benchmark Results & Performance Metrics

> ⚠️ **Benchmark Disclaimer:** Benchmark results were obtained on Apple Silicon M2 using a local loopback (`127.0.0.1`) environment with a mock telemetry generator. Actual production throughput depends on hardware, network topology, and workload characteristics.

Stress test executed on **Apple Silicon M2** pushing **1,000,000 packets** via 50 concurrent workers:

* **Throughput:** **~21.39 Million RPS** (`21,392,567 req/sec`)
* **Execution Time:** **~46.74 ms** (for 1,000,000 packets)
* **Data Integrity:** **100%** (Enforced by CRC32 Checksum & Custom Binary Frame Verification)
* **Error Rate:** **0.00%**

```text
================ STREAM LOAD TEST RESULTS ================
Total Packets Sent : 1000000
Time Elapsed       : 46.745208ms
Throughput (RPS)   : 21392567.13 req/sec
==========================================================
🏗️ Architecture Overview
The system strictly adheres to Clean Architecture and Modular Go principles, achieving zero-allocation hot paths and thread-safe data persistence:

Plaintext
aegis-tracker/
├── cmd/
│   ├── tracker/      # Ingest Engine entry point (Server runner)
│   └── generator/    # High-concurrency benchmark tool (Load tester)
├── internal/
│   ├── api/          # REST API & Web Dashboard Handlers
│   ├── ingest/       # Network abstraction layer & core engine wrapper
│   ├── model/        # Telemetry data schemas & binary deserializers
│   └── store/        # Thread-safe in-memory store (RWMutex protected)
├── web/              # Real-time telemetry dashboard frontend
└── go.mod            # Module dependencies and local SDK bindings
High-Level Data Flow
Plaintext
  +-----------------------+
  |    Stream Generator   |
  +-----------------------+
              │
              ▼ (TCP / Binary Frame)
  +-----------------------+
  |     Aegis SDK Core    |
  +-----------------------+
              │
              ▼ (Packet Handling)
  +-----------------------+
  |  Aegis Tracker Engine |
  |     (Ingest Layer)    |
  +-----------------------+
              │
              ▼ (Thread-Safe Persistence)
  +-----------------------+
  |      MemoryStore      |
  +-----------------------+
              │
              ▼ (JSON Endpoints)
  +-----------------------+
  |        REST API       |
  +-----------------------+
              │
              ▼ (HTTP Polling / WS)
  +-----------------------+
  |     Live Dashboard    |
  +-----------------------+
💻 Quick Start
1. Launch Ingestion Engine & REST API
Bash
go run ./cmd/tracker
2. Run High-Concurrency Load Test
Bash
go run ./cmd/generator
3. Open Real-Time Dashboard
Access http://localhost:8080 to monitor live system metrics, active fleet devices, and real-time throughput graphics.