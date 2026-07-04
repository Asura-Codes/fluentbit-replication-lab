package sender

import (
	"strings"
	"testing"

	"github.com/fluentbit-replication/producer_syslog/internal/generator"
)

func TestFormatSyslog_Format(t *testing.T) {
	entry := generator.LogEntry{
		Timestamp:    "2026-07-03T12:00:00.000000Z",
		Level:        "INFO",
		Logger:       "log-generator",
		Sequence:     1,
		SeqID:        "gen1-0000000001",
		GenerationID: "gen1",
		Message:      "Test log entry #1",
		AppID:        "producer-app",
		TraceID:      "trace-0000000001",
	}

	line := FormatSyslog(entry, "receiver1")

	if !strings.HasPrefix(line, "<14>1 ") {
		t.Errorf("expected syslog priority/version prefix, got %q", line)
	}

	if !strings.Contains(line, "receiver_id=\"receiver1\"") {
		t.Errorf("expected receiver_id, got %q", line)
	}

	if !strings.Contains(line, "seq_id=\"gen1-0000000001\"") {
		t.Errorf("expected seq_id, got %q", line)
	}

	if !strings.Contains(line, "level=\"INFO\"") {
		t.Errorf("expected level, got %q", line)
	}

	if !strings.Contains(line, "Test log entry #1") {
		t.Errorf("expected message, got %q", line)
	}
}

func TestFormatSyslog_AllLevels(t *testing.T) {
	levels := []generator.Level{"INFO", "WARN", "ERROR", "DEBUG"}
	for _, l := range levels {
		entry := generator.LogEntry{
			Timestamp:    "2026-07-03T12:00:00.000000Z",
			Level:        l,
			Logger:       "log-generator",
			Sequence:     1,
			SeqID:        "g-1",
			GenerationID: "g",
			Message:      "test",
			AppID:        "app",
			TraceID:      "t-1",
		}
		line := FormatSyslog(entry, "receiver1")
		if !strings.Contains(line, "level=\""+string(l)+"\"") {
			t.Errorf("expected level %q in syslog line: %q", l, line)
		}
	}
}

func TestFormatSyslog_NoNewline(t *testing.T) {
	entry := generator.LogEntry{
		Timestamp: "2026-07-03T12:00:00.000000Z",
		Level:     "INFO",
		Logger:    "log-generator",
		Sequence:  1,
		SeqID:     "g-1", GenerationID: "g",
		Message: "test", AppID: "app", TraceID: "t-1",
	}

	line := FormatSyslog(entry, "receiver1")
	if strings.Contains(line, "\n") {
		t.Errorf("syslog line should not contain newline: %q", line)
	}
}
