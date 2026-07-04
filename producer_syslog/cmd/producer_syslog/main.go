package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/fluentbit-replication/producer_syslog/internal/generator"
	"github.com/fluentbit-replication/producer_syslog/internal/sender"
	"github.com/fluentbit-replication/producer_syslog/internal/writer"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	logRate, _ := strconv.Atoi(getEnv("LOG_RATE", "10"))
	appID := getEnv("APP_ID", "producer-app")
	receiverID := getEnv("RECEIVER_ID", "receiver")
	sourceDir := getEnv("SOURCE_DIR", "/logs/source")
	syslogAddr := getEnv("SYSLOG_ADDR", "127.0.0.1:2514")

	if logRate < 1 {
		logRate = 1
	}

	gen := generator.NewGenerator(appID)

	jsonWriter, err := writer.NewWriter(sourceDir, 30*time.Second)
	if err != nil {
		log.Fatalf("Failed to create JSON writer: %v", err)
	}
	defer jsonWriter.Close()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(time.Second / time.Duration(logRate))
	defer ticker.Stop()

	log.Printf("Starting producer_syslog [app_id=%s, receiver_id=%s, gen=%s] rate=%d/s syslog=%s",
		appID, receiverID, gen.GenerationID(), logRate, syslogAddr)

	done := false
	var conn net.Conn
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()

	for !done {
		select {
		case <-sigCh:
			log.Println("Shutting down...")
			done = true
		case <-ticker.C:
			entry, data, err := gen.Next()
			if err != nil {
				log.Printf("Error generating log: %v", err)
				continue
			}

			if err := jsonWriter.Write(data); err != nil {
				log.Printf("Error writing source log: %v", err)
			}

			syslogLine := sender.FormatSyslog(entry, receiverID)

			if conn == nil {
				conn, err = net.DialTimeout("tcp", syslogAddr, 5*time.Second)
				if err != nil {
					log.Printf("Error connecting to syslog: %v", err)
					continue
				}
			}

			_, err = fmt.Fprintf(conn, "%s\n", syslogLine)
			if err != nil {
				log.Printf("Error sending syslog (reconnecting): %v", err)
				if conn != nil {
					conn.Close()
					conn = nil
				}
				conn, err = net.DialTimeout("tcp", syslogAddr, 5*time.Second)
				if err != nil {
					log.Printf("Error reconnecting to syslog: %v", err)
					continue
				}
				_, err = fmt.Fprintf(conn, "%s\n", syslogLine)
				if err != nil {
					log.Printf("Error sending syslog after reconnect: %v", err)
				}
			}

			if gen.CurrentSeq()%100 == 0 {
				log.Printf("Generated %d log entries (gen=%s)", gen.CurrentSeq(), gen.GenerationID())
			}
		}
	}

	fmt.Fprintf(os.Stderr, "Total log entries generated: %d (gen=%s)\n",
		gen.CurrentSeq(), gen.GenerationID())
}
