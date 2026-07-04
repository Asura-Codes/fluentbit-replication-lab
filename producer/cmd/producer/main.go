package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/fluentbit-replication/producer/internal/generator"
	"github.com/fluentbit-replication/producer/internal/rotator"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	logDir := getEnv("LOG_DIR", "/logs")
	rotationSec, _ := strconv.Atoi(getEnv("ROTATION_INTERVAL", "30"))
	logRate, _ := strconv.Atoi(getEnv("LOG_RATE", "10"))
	appID := getEnv("APP_ID", "producer-app")

	if logRate < 1 {
		logRate = 1
	}
	if rotationSec < 1 {
		rotationSec = 30
	}

	interval := time.Duration(rotationSec) * time.Second

	gen := generator.NewGenerator(appID)

	rot, err := rotator.NewRotator(logDir, interval)
	if err != nil {
		log.Fatalf("Failed to create rotator: %v", err)
	}
	defer rot.Close()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(time.Second / time.Duration(logRate))
	defer ticker.Stop()

	log.Printf("Starting log producer [app_id=%s, gen=%s] rate=%d/s rotation=%ds dir=%s",
		appID, gen.GenerationID(), logRate, rotationSec, logDir)

	done := false
	for !done {
		select {
		case <-sigCh:
			log.Println("Shutting down...")
			done = true
		case <-ticker.C:
			data, err := gen.Next()
			if err != nil {
				log.Printf("Error generating log: %v", err)
				continue
			}
			if err := rot.Write(data); err != nil {
				log.Printf("Error writing log: %v", err)
			}
			if gen.CurrentSeq()%100 == 0 {
				log.Printf("Generated %d log entries (gen=%s)", gen.CurrentSeq(), gen.GenerationID())
			}
		}
	}

	fmt.Fprintf(os.Stderr, "Total log entries generated: %d (gen=%s)\n",
		gen.CurrentSeq(), gen.GenerationID())
}
