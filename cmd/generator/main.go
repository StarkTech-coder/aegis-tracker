package main

import (
	"aegis/pkg/aegis"
	"bufio"
	"fmt"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const (
	targetAddr   = "127.0.0.1:9090"
	workerCount  = 50      // Optimal worker count based on benchmark tests
	totalPackets = 1000000 // Total number of packets: 1 Million
)

func main() {
	log.Println("[+] Starting Aegis Stream Generator...")
	log.Printf("[+] Target: %s | Workers: %d | Total Packets: %d\n", targetAddr, workerCount, totalPackets)

	packet := aegis.NewPacket([]byte("AEGIS_TELEMETRY_FRAME_DATA_MOCK"))
	validFrame, err := packet.Serialize()
	if err != nil {
		log.Fatalf("[-] Failed to serialize Aegis packet: %v", err)
	}

	var wg sync.WaitGroup
	var processed uint64
	startTime := time.Now()

	packetsPerWorker := totalPackets / workerCount

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			conn, err := net.Dial("tcp", targetAddr)
			if err != nil {
				log.Printf("[-] Worker %d failed to connect: %v\n", workerID, err)
				return
			}
			defer func() {
				_ = conn.Close()
			}()

			// Large buffer for smooth TCP streaming
			writer := bufio.NewWriterSize(conn, 128*1024)

			for j := 0; j < packetsPerWorker; j++ {
				_, err := writer.Write(validFrame)
				if err != nil {
					return
				}
				atomic.AddUint64(&processed, 1)
			}
			// Flush buffered stream once worker completes execution
			_ = writer.Flush()
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)
	reqPerSec := float64(processed) / duration.Seconds()

	fmt.Println("\n================ STREAM LOAD TEST RESULTS ================")
	fmt.Printf("Total Packets Sent : %d\n", processed)
	fmt.Printf("Time Elapsed       : %v\n", duration)
	fmt.Printf("Throughput (RPS)   : %.2f req/sec\n", reqPerSec)
	fmt.Println("==========================================================")
}
